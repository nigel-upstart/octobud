# Contributing to Octobud

Thank you for your interest in contributing to Octobud! This document provides guidelines and instructions for contributing.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Project Structure](#project-structure)
- [Development Setup](#development-setup)
- [Making Changes](#making-changes)
- [Submitting a Pull Request](#submitting-a-pull-request)
- [Code Style](#code-style)
- [Testing](#testing)
- [Documentation](#documentation)

## Code of Conduct

This project follows our [Code of Conduct](../CODE_OF_CONDUCT.md). By participating, you are expected to uphold this code.

## Getting Started

### Types of Contributions

We welcome many types of contributions:

- **Bug fixes** - Fix issues in the codebase
- **Features** - Add new functionality
- **Documentation** - Improve or add documentation
- **Tests** - Improve test coverage
- **Bug reports** - Report issues you encounter
- **Feature requests** - Suggest new features

### Before You Start

1. Check if there's an existing issue for what you want to work on
2. For significant changes, open an issue first to discuss the approach
3. For bugs, check if it's already been reported

## Project Structure

```
octobud/
├── backend/           # Go backend (runs locally)
│   ├── cmd/
│   │   └── octobud/  # Main entry point (single binary)
│   ├── internal/     # Internal packages
│   │   ├── api/      # HTTP handlers
│   │   ├── core/     # Business logic services
│   │   ├── db/       # Database layer
│   │   │   └── sqlite/ # SQLite queries (sqlc generated)
│   │   ├── github/   # GitHub API client
│   │   ├── jobs/     # Background job scheduler
│   │   ├── sync/     # Sync service
│   │   └── query/    # Query language parser
│   └── web/          # Embedded frontend assets
├── api/              # OpenAPI contract (generated from backend/internal/api/contract)
├── clients/
│   └── tui/          # Terminal inbox, its own Go module (cmd/octobud-tui)
├── frontend/         # Svelte 5 + SvelteKit frontend
│   └── src/
│       ├── lib/      # Components and utilities
│       └── routes/   # SvelteKit routes
└── docs/             # Documentation
```

For a detailed architecture overview, see [ARCHITECTURE.md](ARCHITECTURE.md).

## Development Setup

### Prerequisites

- **Go** 1.21+
- **Node.js** 18+ and npm
- **GitHub account** - Use either OAuth or a Personal Access Token (PAT). Both work equally well - choose OAuth for convenience, or PAT if your organization disables OAuth apps or you have multiple GitHub orgs. PAT requires the following scopes ([create one here](https://github.com/settings/tokens)):
  - `repo`
  - `notifications`
  - `read:discussions`
  
  See the [OAuth Setup Guide](guides/oauth-setup.md) or [Personal Access Token Setup Guide](guides/personal-access-token-setup.md) for detailed instructions.

No external dependencies required - Octobud uses SQLite and runs as a single desktop application binary.

### Setup

```bash
# Clone and setup
git clone https://github.com/octobud-hq/octobud.git
cd octobud
make setup
```

This installs Go tools and npm dependencies.

### Start Development Servers

Run in separate terminals:

```bash
make backend-dev    # Terminal 1 - Backend runs locally (port 8080 for dev)
make frontend-dev   # Terminal 2 - Frontend with hot reload (port 5173)
```

Open http://localhost:5173 and connect your GitHub account. Choose either OAuth or a Personal Access Token (PAT) - both work equally well. OAuth is convenient, while PAT is recommended if your organization disables OAuth apps or you have multiple GitHub orgs. You can configure either method in the app (Settings → Account). See the [OAuth Setup Guide](guides/oauth-setup.md) or [Personal Access Token Setup Guide](guides/personal-access-token-setup.md) for detailed instructions.

### All Available Commands

| Command | Description |
|---------|-------------|
| `make setup` | First-time setup (install tools, deps) |
| `make install-tools` | Install Go tools (goose, sqlc, mockgen) |
| `make frontend-install` | Install frontend npm dependencies |
| `make generate` | Generate code (sqlc queries, mocks, API contract and types) |
| `make generate-api` | Regenerate `api/openapi.json` and the GUI/TUI API types after changing API handlers |
| `make backend-dev` | Run backend locally (for development) |
| `make frontend-dev` | Run frontend dev server locally |
| `make dev` | Run backend locally (alias) |
| `make build` | Build desktop app binary (macOS) |
| `make build-tui` | Build the terminal inbox into `bin/octobud-tui` |
| `make build-macos` | Build signed macOS .app + .pkg installer |
| `make run` | Build and run locally |
| `make format` | Format all code (backend, frontend and terminal inbox) |
| `make lint` | Lint all code (backend, frontend and terminal inbox); Go code with `gofumpt`, `go vet` and `strictvet` |
| `make test` | Run all tests (backend, frontend and terminal inbox) |
| `make test-integration` | Run integration tests |
| `make clean` | Remove built binaries |

## Making Changes

### Branch Naming

Use descriptive branch names:

- `feature/add-snooze-reminder`
- `fix/notification-sync-error`
- `docs/update-readme`
- `refactor/query-parser`

### Commit Messages

Write clear, concise commit messages:

```
Short summary (50 chars or less)

More detailed explanation if needed. Wrap at 72 characters.
Explain what and why, not how.

Fixes #123
```

### Code Changes

1. Create a branch from `main`
2. Make your changes
3. Add or update tests as needed
4. Ensure all tests pass
5. Update documentation if needed

## Submitting a Pull Request

### Before Submitting

- [ ] Code follows the style guidelines
- [ ] Tests pass locally (`make test`)
- [ ] New code has appropriate test coverage
- [ ] Documentation is updated if needed
- [ ] Commit messages are clear and descriptive

### PR Description

Include in your PR description:

1. **What** - Brief description of the change
2. **Why** - Motivation for the change
3. **How** - High-level approach (if not obvious)
4. **Testing** - How you tested the changes
5. **Screenshots** - For UI changes

### Review Process

1. A maintainer will review your PR
2. Address any feedback
3. Once approved, a maintainer will merge

## Code Style

Before committing, run from the project root:

```bash
make format    # Format all code
make lint      # Check for issues
```

### Go (Backend and TUI)

- Follow standard Go conventions
- Use `make format-backend` or `make format-tui` to format Go code. Make runs
  a pinned `gofumpt` version via `go run`, with no separate install step.
- `make lint` checks Go formatting with `gofumpt` and runs `go vet`, including
  on tests. It also runs `strictvet` (with stricter official analyzers such
  as strict `shadow`, `nilness` and `unusedwrite`) on non-test code. Fix
  findings in the code; there are no `//nolint` suppressions. See [ADR 0001](adr/0001-hexagonal-architecture.md#formatting-and-vetting).
- Use meaningful variable and function names
- Add comments for exported functions
- Handle errors explicitly

### TypeScript/Svelte (Frontend)

- Follow the existing code style
- Use TypeScript for type safety
- Prefer composition over inheritance
- Keep components focused and small

### General

- Keep functions small and focused
- Prefer clarity over cleverness
- Add comments for complex logic
- Remove commented-out code

## Testing

Run all tests from the project root:

```bash
make test             # Run all tests (backend + frontend + terminal inbox)
make test-backend     # Backend only
make test-frontend    # Frontend only
make test-tui         # Terminal inbox only (clients/tui)
make test-integration # Integration tests
```

### Test Guidelines

- Write tests for new features
- Add regression tests for bug fixes
- Aim for meaningful coverage, not 100%
- Use table-driven tests in Go where appropriate
- Please do manual testing of new features and check for regressions if touching an existing feature ;)

## Documentation

### When to Update Docs

- Adding new features
- Changing existing behavior
- Adding configuration options
- Changing API endpoints or routes

### Documentation Structure

```
docs/
├── README.md              # Documentation index
├── start-here.md          # Initial setup and core workflows
├── installation.md          # Installation and configuration
├── guides/                # User guides and reference
│   ├── query-syntax.md
│   ├── keyboard-shortcuts.md
│   └── views-and-rules.md
├── concepts/              # How things work under the hood
│   ├── action-hints.md
│   ├── query-engine.md
│   └── sync.md
└── security/              # Security documentation
    └── ...
```

## Questions?

- Open a [Discussion](https://github.com/octobud-hq/octobud/discussions) for questions
- Join our community chat (if available)
- Check existing issues and discussions

Thank you for contributing! 🎉
