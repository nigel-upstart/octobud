# Architecture Overview

This document provides a high-level overview of Octobud's architecture for developers.

## Overview

Octobud is a desktop application for managing GitHub notifications. It consists of:

- **Backend**: Go-based HTTP server with SQLite database
- **Frontend**: SvelteKit web application
- **Terminal inbox**: `octobud-tui`, a terminal client for a running backend
- **Desktop Integration**: macOS menu bar integration (via systray)

The application runs as a single binary with an embedded frontend, accessible via a local web interface. Both the GUI and the terminal inbox talk to the backend only over its HTTP/SSE API. The terminal inbox is a separate Go module (`clients/tui`) that doesn't depend on the backend module; a test in it fails if it ever does.

The backend is moving to a hexagonal (ports and adapters) architecture. See
[ADR 0001](adr/0001-hexagonal-architecture.md) for the layers, dependency
rules, and migration plan. `internal/architecture` enforces the rules in
`go test ./...`; its allowlist of known violations is empty.

## Project Structure

```
octobud/
├── backend/              # Go backend
│   ├── cmd/octobud/     # Main entry point and composition root
│   ├── internal/
│   │   ├── api/         # HTTP handlers
│   │   ├── app/         # Builds the application services (composition root)
│   │   ├── architecture/ # Import-boundary test (ADR 0001)
│   │   ├── changes/     # Change notifications and the /api/events stream
│   │   ├── core/        # Business logic services
│   │   ├── db/          # Database layer (SQLite)
│   │   ├── github/      # GitHub API client
│   │   ├── jobs/        # Background job scheduler
│   │   ├── query/       # Query language parser/evaluator
│   │   ├── sync/        # Sync service
│   │   └── tray/        # System tray integration
│   └── web/             # Embedded frontend assets
├── api/                 # OpenAPI contract (generated from the backend)
├── clients/
│   └── tui/             # Terminal inbox: its own Go module (HTTP/SSE client)
│       ├── cmd/octobud-tui/          # Entry point
│       ├── internal/tui/             # Terminal UI
│       ├── internal/tui/apitypes/    # Types generated from api/openapi.json
│       └── tools/                    # Pinned code generators (oapi-codegen)
├── frontend/            # SvelteKit frontend
│   └── src/
│       ├── lib/         # Components and utilities
│       └── routes/      # SvelteKit routes
├── tools/
│   └── strictvet/       # Strict go vet for make lint: its own Go module
└── docs/                # Documentation
    └── adr/             # Architecture decision records
```

## Backend Architecture

### Composition Root

`cmd/octobud` is the only production code that wires adapters to ports. It
opens the SQLite store, builds the GitHub adapters (API client, release
client for update checks, OAuth device flow), the application services and
the scheduler, and hands the services to the HTTP API as `api.Services`.
It also connects the menu bar tray to the API's navigation stream (the tray's
`Navigator` port). Handlers never construct services or touch the store.

### Database Layer

- **SQLite**: Single-file database for local storage
- **sqlc**: Generates type-safe Go code from SQL queries
- **goose**: Database migrations

Key tables:
- `notifications`: GitHub notification data
- `repositories`: Repository information
- `pull_requests`: PR metadata
- `tags`: User-defined tags
- `views`: Saved filter views
- `rules`: Automation rules
- `users`: User configuration and sync settings

### API Layer

- **Router**: Chi router handling `/api/*` endpoints
- **Handlers**: HTTP handlers in `internal/api/*`
  - `notifications/`: Notification CRUD operations
  - `oauth/`: GitHub OAuth device flow
  - `user/`: User settings and token management
  - `tags/`, `views/`, `rules/`: Resource management
  - `sync/`: Sync operations

### Core Services

- **TokenManager**: Manages GitHub token storage (Keychain on macOS, encrypted SQLite elsewhere)
- **SyncService**: Handles syncing notifications from GitHub API
- **JobScheduler**: Background job queue for async operations
- **UpdateService**: Checks for new releases through a `ReleaseSource` port (GitHub adapter)
- **QueryEngine**: Parses and evaluates notification queries

### GitHub Integration

- **OAuth Device Flow**: For user authentication
- **Personal Access Tokens**: Alternative auth method
- **API Client**: Wraps GitHub REST API calls
- **Rate Limiting**: Respects GitHub rate limits

### Query Language

Custom query language for filtering notifications:
- Parsed into AST (`internal/query/parse/`)
- Evaluated against notifications (`internal/query/eval/`)
- Converted to SQL for efficient database queries (`internal/query/sql/`)

Examples:
- `is:unread type:PullRequest`
- `repo:owner/name reason:mention`
- `author:dependabot`

## Frontend Architecture

### SvelteKit

- **Framework**: Svelte 5 with SvelteKit
- **Routing**: File-based routing in `routes/`
- **State Management**: Svelte stores for global state
- **Styling**: Tailwind CSS

### Key Components

- **NotificationView**: Main notification list view
- **InlineDetailView**: Side panel for notification details
- **QueryInput**: Search/filter input with autocomplete
- **Settings**: User settings management

### State Management

- **Stores**: Svelte stores in `src/lib/stores/`
  - `notificationStore`: Notification data
  - `viewStore`: Current view and navigation
  - `settingsStore`: User preferences

### API Client

- Type-safe API client in `src/lib/api/`
- Handles authentication, error handling, and request/response serialization

## Data Flow

### Initial Sync

1. User authenticates via OAuth or PAT
2. Token stored securely (Keychain or encrypted SQLite)
3. Initial sync fetches notifications from GitHub API
4. Data stored in local SQLite database
5. Frontend queries local database for fast access

### Ongoing Sync

1. Background job periodically syncs new/updated notifications
2. Changes pushed to frontend via Server-Sent Events (SSE)
3. Frontend updates stores and UI reactively

### User Actions

1. User performs action (archive, star, etc.)
2. Frontend sends API request
3. Backend updates database and GitHub API
4. Response sent back to frontend
5. UI updates reactively

## Security Considerations

### Token Storage

- **macOS**: Stored in macOS Keychain (`keybase/go-keychain`)
- **Linux/Windows**: AES-256-GCM encrypted in SQLite
  - Encryption key stored in `.token_key` file (0600 permissions)
  - Note: Key stored alongside database (improvement needed for future)

### Input Validation

- **SQL Injection**: All queries use parameterized statements (via sqlc)
- **XSS**: Frontend uses DOMPurify for sanitizing markdown content
- **Query Parsing**: Custom parser prevents injection in query language

### Network Security

- **HTTPS**: Local-only HTTP server (localhost)
- **Certificate Validation**: All GitHub API calls verify certificates
- **Rate Limiting**: Respects GitHub API rate limits

## Platform Support

### macOS

- Full support with menu bar integration
- Auto-start capability
- Secure Keychain storage
- Native app bundle (.app)

### Linux & Windows

- Core functionality works
- Menu bar integration not available
- Auto-start requires manual configuration
- Encrypted token storage (local key)

## Development

### Building

```bash
# Build all
make build

# Development mode (hot reload)
make backend-dev    # Terminal 1
make frontend-dev   # Terminal 2
```

### Database Migrations

```bash
cd backend
goose -dir internal/db/sqlite/migrations sqlite3 path/to/db.db up
```

### Code Generation

```bash
make generate      # Runs sqlc, mockgen and generate-api
make generate-api  # Regenerates api/openapi.json and the GUI/TUI API types
```

The HTTP API contract, `api/openapi.json`, is generated from the Go handler
types. See [ADR 0001](adr/0001-hexagonal-architecture.md#api-contract).

## Dependencies

### Backend

- Go 1.26+
- SQLite (via modernc.org/sqlite)
- Chi (HTTP router)
- Zap (logging)
- systray (menu bar)

### Frontend

- Node.js 24+
- Svelte 5
- SvelteKit
- Tailwind CSS
- DOMPurify (XSS prevention)

## Performance Considerations

- **Local Database**: Fast queries without network latency
- **Caching**: Repository and PR data cached locally
- **Incremental Sync**: Only fetches new/updated notifications
- **Lazy Loading**: Frontend loads data as needed
- **Background Jobs**: Heavy operations run asynchronously

## Future Improvements

- Better token security on Linux/Windows (use system keychains)
- Multi-user support
- GitHub Enterprise support
- Cross-platform menu bar integration

