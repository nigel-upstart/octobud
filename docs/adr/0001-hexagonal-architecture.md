# ADR 0001: Hexagonal architecture (ports and adapters)

- **Status:** Accepted
- **Date:** 2026-12-04

## Context

Octobud is one desktop binary: a Go backend that syncs GitHub notifications into
SQLite and serves an HTTP API, plus two clients, the SvelteKit GUI (embedded in
the binary) and the terminal inbox (`octobud-tui`).

Both clients already talk to the backend only over HTTP, and storage and GitHub
each sit behind an interface. But the boundaries leak:

- **Persistence types are the domain model.** sqlc row types such as
  `db.Notification` (with `sql.Null*` fields) flow through the core services,
  the query engine, jobs, and the HTTP handlers. `models` depends on `db`.
- **Application code imports concrete adapters.** `sync`, `jobs`, `core/github`
  and HTTP handlers import the GitHub client implementation; `jobs` imports the
  SQLite adapter.
- **Use cases live in HTTP handlers.** PR status caching, merge orchestration,
  review comments, and timeline calls run in handlers that use the store and
  GitHub client directly.
- **Clients depend on backend internals.** The TUI imports backend packages
  instead of an API contract; the GUI maintains hand-written copies of the API
  types.
- **Change events are inferred by HTTP middleware** ("a successful write
  probably changed something") instead of being published by the code that
  changes data.

## Decision

Structure the backend as a hexagon, with dependencies pointing inward:

```
                  clients: GUI (SvelteKit), TUI (own Go module)
                                     │  HTTP/SSE API contract (OpenAPI, generated from Go)
        ┌────────────────────────────▼────────────────────────────┐
        │ driving adapters: internal/api, internal/server,        │
        │                   change stream (SSE)                   │
        │   ┌─────────────────────────────────────────────────┐   │
        │   │ application: use-case services, ports           │   │
        │   │   (internal/core, internal/sync, internal/jobs) │   │
        │   │   ┌─────────────────────────────────────────┐   │   │
        │   │   │ domain: entities, query language        │   │   │
        │   │   │   (internal/models, internal/query)     │   │   │
        │   │   └─────────────────────────────────────────┘   │   │
        │   └─────────────────────────────────────────────────┘   │
        │ driven adapters: SQLite (internal/db/sqlite), GitHub    │
        │   (internal/github), keychain/crypto, OS actions, tray  │
        └─────────────────────────────────────────────────────────┘
                 composition root: cmd/octobud wires adapters to ports
```

### Layers and allowed dependencies

| Layer | Packages (today) | May depend on |
|---|---|---|
| Domain | `internal/models`, `internal/query/...` | Standard library (no I/O) |
| Application | `internal/core/...`, `internal/sync`, `internal/jobs/...` | Domain; ports it owns (including the store port, `internal/db`) |
| Driving adapters | `internal/api/...`, `internal/server`, `internal/changes` | Application services |
| Driven adapters | `internal/db/sqlite/...`, `internal/github`, `internal/xcrypto`, `internal/osactions`, `internal/tray` | Domain; the ports they implement |
| Clients | GUI (`frontend/`), TUI (`clients/tui`, its own Go module) | The API contract only |
| Composition root | `cmd/octobud`; the service builder `internal/app` | Everything (`internal/app`: everything but concrete adapters, which its callers pass in) |

Rules that follow:

1. **Ports are owned by the application**, defined in terms of domain types,
   and implemented by adapters. Domain and application code never import
   `net/http`, `database/sql`, or an adapter package.
2. **Domain types don't depend on persistence.** Mapping to and from sqlc rows
   happens only inside the SQLite adapter. The query language's SQL builder is
   a persistence concern.
3. **HTTP handlers are thin**: decode a request, call an application service,
   encode a response. They don't use the store or GitHub client directly.
4. **Changes are published by the application** through a port when data
   actually changes; the SSE stream is a driving adapter subscribed to it.
5. **Clients depend only on the API contract.** The contract is an OpenAPI
   document **generated from the Go handler code**, covering the REST routes
   and the change stream. The GUI's TypeScript types and the TUI's Go client
   are generated from it, and contract tests keep server and spec in sync.
6. **The TUI is its own Go module** with no dependency on the backend module.

Driven adapters may not import the application, so ports are expressed in
standard-library and domain types (plus the shared GitHub wire types in
`internal/github/types`), and adapters satisfy them structurally; adapter tests assert that they do. Errors the
application branches on are domain sentinels (such as
`models.ErrMergeQueueUnavailable`) or small interfaces the application owns
(such as `retry.StatusError`), so `errors.Is` and `errors.As` work across the
boundary.

### Enforcement

`internal/architecture` contains a test, run by `go test ./...`, that checks
every production import in the backend module against these rules. During
the migration, existing violations were listed in an allowlist, each tagged
with the step that removed it; the test fails on any violation not listed
**and** on allowlist entries that no longer occur, so the list could only
shrink. Since `composition-root` the allowlist is empty: every production
import follows the rules, and a new violation fails the test. Generated mocks
and the integration harness (`backend/integration/...`), which wire real
adapters on purpose, are not checked.

The clients are outside the backend module. The TUI is its own module,
`clients/tui`, with a test that fails if its `go.mod` requires or replaces the
backend module or any of its packages (tests included) depend on it.

### Formatting and vetting

Go code is checked only with official Go tooling. golangci-lint and its
third-party formatters (`gofumpt`, `goimports`, `golines`) were removed, and
so were the `//nolint` directives they read. `make format` and `make lint`
run the checks for the backend and for the TUI module (`make lint-tui`), and
CI fails on any finding:

- **`gofmt -s`** for formatting.
- **`go vet`** with its default analyzers, on all code: tests and the
  build-tagged integration tests included.
- **`strictvet`** on non-test code (`-test=false`), including the
  integration harness's non-test files. `tools/strictvet` is a
  `multichecker` built from the official `golang.org/x/tools` analysis
  framework, in its own module so the `golang.org/x/tools` version it pins
  (v0.53.0) changes neither Go module's dependencies. `make lint` rebuilds
  it with the current toolchain before running it. It runs:
  - every analyzer `go vet` runs by default (Go 1.26): `appends`,
    `asmdecl`, `assign`, `atomic`, `bools`, `buildtag`, `cgocall`,
    `composites`, `copylocks`, `defers`, `directive`, `errorsas`,
    `framepointer`, `hostport`, `httpresponse`, `ifaceassert`,
    `loopclosure`, `lostcancel`, `nilfunc`, `printf`, `shift`,
    `sigchanyzer`, `slog`, `stdmethods`, `stdversion`, `stringintconv`,
    `structtag`, `testinggoroutine`, `tests`, `timeformat`, `unmarshal`,
    `unreachable`, `unsafeptr`, `unusedresult` (default functions),
    `waitgroup`;
  - stricter passes `go vet` leaves off: `shadow` with `strict=true`,
    `nilness`, `unusedwrite`, `sortslice`, `sqlrowserr`, `scannererr`,
    `deepequalerrors`, `reflectvaluecompare`, `atomicalign`, `httpmux`,
    `gofixdirective`.

  Not enabled:
  - **`fieldalignment`.** It asks for struct fields to be reordered to save
    padding. Field order is the JSON key order of API responses and of the
    generated `api/openapi.json`, so following it churns the contract and
    the clients without finding a correctness bug.
  - `modernize` and `inline`, which suggest rewrites rather than report
    mistakes (that's `go fix`'s job); `findcall` and `pkgfact`, which are
    examples; `usesgenerics`, which only computes facts.

  Diagnostics in generated files (a `Code generated ... DO NOT EDIT.`
  header, such as sqlc's queries) are dropped, since only the generator
  could fix them; `go vet` still checks those files.

Findings are fixed in the code, not suppressed: there are no `//nolint`-style
comments, and an analyzer's false positive is answered by restructuring the
code. Turning `strictvet` on found 133 `shadow` findings (131 shadowed `err`,
2 shadowed `ok`) and 1 `scannererr` finding; they were fixed by reusing the
enclosing variable or giving the inner one its own name, without changing
behavior. Every change must leave `make lint` clean.

## Migration plan

Each step preserves behavior, ships on its own, and can be reverted alone.

| Step | Scope |
|---|---|
| `adr-boundaries` | This ADR and the boundary test (done). |
| `api-contract` | Generate the OpenAPI contract from Go; contract tests; TUI and GUI use generated types (done; see [API contract](#api-contract)). |
| `domain-types` | Domain entities without `sql.Null*`; row mapping inside the SQLite adapter; one aggregate per commit, starting with notifications (done; see [Domain types](#domain-types)). |
| `github-port` | Narrow, application-owned GitHub ports; merge results and errors become domain types (done). |
| `app-services` | Move PR status, PR actions, comments, timeline, and commits use cases out of handlers (done; see [Application services](#application-services)). |
| `change-events-port` | Services and jobs publish changes; remove the HTTP middleware (done; see [Change events](#change-events)). |
| `jobs-adapter` | Job-queue persistence behind a port; the scheduler stops importing adapters (done; see [Job queue](#job-queue)). |
| `composition-root` | `cmd/octobud` is the only wiring point; update checker and tray become adapters; empty allowlist (done; see [Composition root](#composition-root)). |
| `tui-module` | Move the TUI into its own Go module (done: `clients/tui`; see [Enforcement](#enforcement)). |
| `strict-vet` | Vet non-test code with `go vet`'s analyzers plus stricter official passes; fix every finding; remove `//nolint` (done; see [Formatting and vetting](#formatting-and-vetting)). |

All steps are done, and the refactor is complete. The sections below record
what each step did and what it left open.

## API contract

The contract is `api/openapi.json` (OpenAPI 3.0) at the repository root.
Don't edit it by hand.

- **Source.** `backend/internal/api/contract` lists every route that
  `api.Handler.RegisterAllRoutes` serves, with the Go types its handler
  decodes and encodes, the documented statuses, and the server-sent events of
  `/api/events` and `/api/navigation-events`. Every route also documents
  `helpers.ErrorResponse` as its default response.
- **Generator.** `backend/cmd/openapi` reflects the table with
  [swaggest/openapi-go](https://github.com/swaggest/openapi-go). Schemas follow
  `encoding/json`: json tags name properties, pointers, slices and maps are
  nullable, `json.RawMessage` and `interface{}` accept any value, and
  `time.Time` is a `date-time` string. Properties without `omitempty` are
  required in types that only appear in responses. Request bodies never
  require properties, because the decoder doesn't either.
- **Regenerate** everything with `make generate-api` from the repository
  root. That runs `go generate ./internal/api/contract` in `backend/`,
  `go generate ./internal/tui/apitypes` in `clients/tui/`, and
  `npm run generate:api` in `frontend/`.
- **Clients.**
  - The TUI (`clients/tui`, module
    `github.com/octobud-hq/octobud/clients/tui`) decodes responses into
    models generated by oapi-codegen (`internal/tui/apitypes`) and maps them
    to its own view models. oapi-codegen is pinned in a separate tools module,
    `clients/tui/tools/go.mod`, so its dependencies don't change the TUI's.
  - The GUI's types are generated by openapi-typescript into
    `frontend/src/lib/api/generated/openapi.ts`. Adoption is gradual: today
    only `pullRequestLifecycle.ts` uses them. Move other modules in
    `src/lib/api/` from hand-written interfaces to the generated schemas as
    they change.
- **Tests.**
  - `internal/api/contract` checks that the committed spec matches the
    generator.
  - The same package checks, with `chi.Walk`, that the table lists exactly
    the routes the router serves.
  - Contract tests run the real handlers against a SQLite store and validate
    the responses against the spec with
    [santhosh-tekuri/jsonschema](https://github.com/santhosh-tekuri/jsonschema).
    They cover notification list and detail, views, PR status refresh, PR
    actions, and the change stream's `hello` event.
  - `clients/tui/internal/tui/apitypes` and a vitest in the frontend fail
    when their generated types are stale.

Changing the API means changing the handler types (and the table if a route
or status changes), running `make generate-api`, and committing the
regenerated files.

The TUI's help documents the query syntax, which the backend owns. Since the
TUI can't import `internal/query`, its `help_test.go` writes every documented
query to `clients/tui/internal/tui/testdata/help-queries.txt` (and fails when
that file is stale), and the backend's `internal/query` test parses each line.

## Domain types

After `domain-types`, no domain or application package imports
`database/sql`, and the domain imports nothing from persistence.

- **Domain.** `internal/models` depends only on the standard library.
  Optional values are pointers (`models.SyncState` and `models.User.MutedUntil`
  hold `*time.Time`); JSON shapes didn't change.
- **Store port.** `internal/db` is the application's persistence port: the
  `Store` interface and the records and parameters it exchanges
  (`db.Notification`, `db.UpsertNotificationParams`, ...). Nullable fields use
  port-owned types (`db.NullString`, `NullInt64`, `NullInt32`, `NullBool`,
  `NullTime`, `NullRawMessage`) with the same field names as `sql.Null*`, so
  code that reads `.String` or `.Valid` didn't change. Missing records are
  `db.ErrNotFound`, which is the domain's `models.ErrNotFound` (see
  [Application services](#application-services)). Conversion between records and domain types lives in
  `internal/db/domain.go`: `ToModel` methods on records, `Ptr` and `OrEmpty`
  accessors on the null types, and constructors such as `db.TimePtr` and
  `db.NonBlankString`. They're methods where possible, so a handler holding a
  record can convert it without importing the port. Only `factory.go`, which
  opens the connection for the composition root, still imports
  `database/sql`.
- **SQLite adapter.** `internal/db/sqlite` maps sqlc rows to port records and
  back, including null values (`store.go`), and reports missing rows with an
  error that matches only `db.ErrNotFound` and keeps the driver's message.
  `sql.ErrNoRows` doesn't leave the adapter. (Until `app-services` it also
  matched `sql.ErrNoRows` for handlers that still checked it.)
- **Query language.** `internal/query` parses and validates a query and
  returns a `query.NotificationQuery`: the syntax tree, the default lifecycle
  filters it implies (inbox, muted-only or none), optional repository and
  notification restrictions, and paging. The store port takes that type.
  The SQL compiler is part of the adapter, `internal/db/sqlite/sqlquery`, and
  its tests still check the exact SQL. `query/eval` and the action hints
  evaluate `models.Notification`. Values the validator accepts but no store can
  run (`merged:` and `draft:` values) still fail in `BuildQuery` with
  `ErrSQLGenerationFailed`, so they stay invalid-query errors.
- **Boundary test.** `internal/db/sqlite/...` counts as the SQLite adapter, so
  `sqlquery` gets the adapter rules.

Not done here: services still pass store records (`db.Notification`, ...)
around and return them to handlers. Records are plain Go types owned by the
port, so this doesn't break the rules above. `app-services` gave the use cases
it moved domain-typed results; see [Application services](#application-services)
for what still returns records.

## Application services

After `app-services`, the PR, timeline and user handlers decode a request,
call an application service, and encode the response. No handler package
imports the store port, and the notifications and user handlers hold neither
the store nor a GitHub client.

- **Pull requests** (`internal/core/pullrequest`).
  - `LifecycleService.Refresh` is the PR status refresh behind
    `POST /api/notifications/pull-request-lifecycle`. It owns the
    concurrency rules the handler had: one refresh at a time behind a
    `TryLock` gate (callers that can't take it get `RetryAfter` instead of
    waiting), at most one GitHub request per 2 s, a 5-minute cache of
    statuses and check/comment rollups per user and notification, a backoff
    of at least a minute after GitHub fails, and conditional persistence
    (a status is saved only if the stored snapshot is unchanged). It returns
    `Changed` only when a status was saved, and only then publishes a change
    (see [Change events](#change-events)).
  - `ActionService` approves, merges (or queues, or enables auto-merge) and
    changes the draft state, and saves outcomes GitHub confirmed
    synchronously (merged, ready, draft) right away.
  - Ports: `NotificationStore` (load a user's notification, conditional
    status update; `db.Store` implements it), `LifecycleFetcher` and
    `GitHubActions` (the GitHub adapter implements them; `internal/api`
    picks `GitHubActions` off the client).
- **Timeline** (`internal/core/timeline`). `Service` serves the timeline,
  inline review comments (threaded by review into `models.ReviewComment`)
  and PR commit authors (`models.CommitAuthor`) of a user's notification,
  through its own `GitHub` port (timeline, discussion comments, review
  comments, commits) and `NotificationStore` port, instead of the wide
  `internal/github/interfaces` client. It still locates subjects with
  `sync.ExtractSubjectInfo`.
- **Notifications** (`internal/core/notification`). Bulk tag changes take a
  `models.BulkOperationTarget` and resolve it (IDs or query) in the service.
- **User** (`internal/core/auth`). `DeleteAllGitHubData` replaces the user
  handler's direct store call.
- **Errors.** Handlers branch on application and domain errors only:
  `models.ErrNotFound` (the store's `db.ErrNotFound` is the same value, so
  services pass store errors through), each service's sentinels (such as
  `pullrequest.ErrNotPullRequest`, `timeline.ErrForbidden`), and the domain's
  declined-change errors. GitHub failures of PR actions match
  `pullrequest.ErrGitHubActionFailed` and keep GitHub's message.
- **Tests.** Use-case tests live with the services and use small in-memory
  fakes or mocks of the ports, not `net/http`; the PR status tests include
  overlapping and concurrent callers and run under `-race`. Handler tests
  mock the service interfaces (`pullrequest.LifecycleRefresher`,
  `pullrequest.ActionRunner`, `timeline.TimelineService`) and check status
  codes, messages and JSON. The contract tests still run the real handlers.

Still open after `app-services`:

- Change publishing stayed in HTTP (the middleware, and the PR status
  handler acting on `Changed`); `change-events-port` moved it into services
  (see [Change events](#change-events)).
- `internal/api` built the services from the store and GitHub client;
  `composition-root` moved that to `cmd/octobud`.
- The diagnostics handler reads GitHub rate limits through its own narrow
  port, `diagnostics.RateLimitFetcher`, which the GitHub adapter implements
  (since `composition-root`; before, it held the whole client interface).
  It's a read-only passthrough, so it has no application service.
- Some service methods the handlers call still return store records:
  `NotificationService` (`GetByGithubID` for the refresh-subject existence
  check, single-notification actions whose results handlers discard) and
  `TagService` (handlers convert with `ToModel`). Moving those signatures to
  domain types is incremental work for whichever step next touches them.

## Job queue

After `jobs-adapter`, `internal/jobs` imports neither `database/sql` nor the
SQLite adapter.

- **Port.** `jobs.JobQueue` is the application's port to the persistent
  queue: `Enqueue`, `Dequeue`, `Ack`, `Nack`, `NackWithDelay`, `ResetStale`
  and `AllStats`. Its records (`db.Job`, `db.EnqueueJobParams`,
  `db.JobQueueStats`, `db.ErrNoJobAvailable`, `db.DefaultJobMaxAttempts`)
  live in the persistence port, `internal/db`, so the adapter can use them
  without importing the application; `internal/jobs` keeps its old names
  (`jobs.Job`, `jobs.EnqueueParams`, ...) as aliases.
- **Adapter.** `internal/db/sqlite/jobqueue` implements it on the `jobs`
  table with the sqlc queries, unchanged: at-least-once delivery, a
  visibility timeout enforced by `ResetStale`, retries with jittered
  exponential backoff (at least the server's `Retry-After` delay for
  `NackWithDelay`), and dead-lettering after `MaxAttempts`. The backoff
  policy stays in the adapter. Its tests run on SQLite and assert that it
  satisfies `jobs.JobQueue`.
- **Scheduler.** `jobs.QueueScheduler` (formerly `SQLiteScheduler`) takes
  the queue through `QueueSchedulerConfig.JobQueue`; `cmd/octobud` passes
  `jobqueue.New(dbConn)`. Its tests use the real adapter. The deprecated
  alias `jobs.SQLiteScheduler` went in `composition-root`, when the user
  handler stopped type-asserting to the concrete scheduler (see
  [Composition root](#composition-root)).

## Composition root

After `composition-root`, `cmd/octobud` is the only production code that
wires adapters to ports, and the boundary allowlist is empty.

- **API services.** `api.NewHandler` takes an `api.Services` struct of
  application services (auth, notifications, repositories, tags, views,
  rules, sync state, timeline, PR lifecycle and actions, sync, scheduler,
  storage cleanup, update checker, OS actions, rate limits) instead of the
  store, and no longer builds any. `cmd/octobud` builds them from the SQLite
  store and the GitHub adapter, sharing the instances the scheduler uses.
  Options remain for HTTP features that are optional route groups: the token
  manager, OAuth, the navigation stream, the change stream and diagnostics.
  A nil service leaves its routes registered; they answer with the same
  errors as before.
- **Service builder.** Since `change-events-port`, `internal/app` builds
  the application services: `app.NewCore(store, github, logger, changes)`
  returns them (the sync service only with a GitHub client),
  `Core.API()` the `api.Services` it built, and `Core.NewScheduler` the
  scheduler on the same instances. Callers add what comes from other
  adapters (scheduler, storage cleanup, update checker, OS actions). It
  takes ports, never concrete adapters; a boundary rule
  (`builder-takes-adapters`) enforces that, and the core and adapters may
  not import it.
- **Test wiring.** The integration harness (`integration/testserver`), the
  contract tests (`internal/api/contract`) and the change tests
  (`internal/api/publish_test.go`) build their services with
  `app.NewCore`, as `cmd/octobud` does; tests that only walk routes pass an
  empty `api.Services{}`.
- **Update checker.** `internal/core/update` owns a `ReleaseSource` port
  (`LatestRelease(ctx, includePrereleases)`), and compares versions and picks
  the platform asset. `internal/github.ReleaseClient` implements it with the
  same GitHub Releases requests, User-Agent, timeout and error messages; the
  wire types are `types.Release` and `types.ReleaseAsset`
  (`internal/github/types`). `update` no longer imports `net/http`.
- **Tray.** `internal/tray` (a driven adapter) declares the `Navigator` port
  it uses to send the GUI to a path. The API's `navigation.Broadcaster`
  satisfies it structurally (asserted in the navigation tests), and
  `cmd/octobud` passes it with `Tray.SetNavigator`. The tray no longer
  imports a driving adapter.
- **Storage cleanup.** `jobs.StorageCleanup` is the retention use case
  behind the storage routes (stats, retention settings, manual cleanup).
  The cleanup handler implements it, and `QueueScheduler.StorageCleanup`
  returns the instance the scheduler runs, so the user handler no longer
  type-asserts to the concrete scheduler.

## Change events

After `change-events-port`, clients learn about changes from the code that
made them. No HTTP middleware infers changes from successful requests, and no
route is exempt.

- **Port.** `core/change.Publisher` (`Changed()`, non-blocking, safe for
  concurrent use, no payload) is owned by the application. `change.Discard`
  ignores changes; `change.Or` turns a nil publisher into it. Services and
  job handlers default to `Discard` and take a publisher with
  `WithChanges`; `app.NewCore` requires one (nil panics; `change.Discard`
  opts out) and gives it to every service it builds.
  `core/change/changetest.Recorder` counts changes in tests.
- **Adapters.** `changes.Notifier` implements the port (driven side: it
  coalesces bursts into one event per window) and serves the SSE stream at
  `/api/events` (driving side). The stream format is unchanged.
- **Wiring.** `cmd/octobud` creates one notifier, passes it to
  `app.NewCore` as the publisher, and serves it with
  `api.WithChangeNotifier`, which only mounts `/api/events`. The core gives
  it to every publishing service, the sync service shared by the API and
  the scheduler, and the scheduler (`QueueSchedulerConfig.Changes`,
  formerly the `OnChange` hook), which passes it to its job handlers. The
  integration and contract harnesses wire it the same way.
- **Publish points.** Each publishes after the write succeeds:
  - `notification.Service`: single actions (read, unread, archive,
    unarchive, mute, unmute, snooze, unsnooze, star, unstar, unfilter,
    timeline seen), tag assign/remove/by-name (once, even when it creates
    the tag),
    and bulk updates and bulk tag changes that affected any notification.
    `UpsertNotification` and `UpdateNotificationSubject` don't publish;
    the sync use cases that call them do.
  - `tag.Service`, `view.Service`, `rules.Service`: create, update, delete,
    reorder (a reorder that fails midway publishes the part it saved), and
    view repository defaults. A view delete declined for linked rules
    publishes nothing.
  - `auth.Service`: the global mute (`UpdateUserMutedUntil`), which the
    clients show, and `DeleteAllGitHubData`. Sync, update and retention
    settings, the GitHub token and identity, and restarts don't change what
    clients display, so they don't publish (the sync jobs they trigger do).
  - `pullrequest.ActionService`: only when it saved a confirmed outcome
    (merged, ready for review, draft). Approve, queue and auto-merge save
    nothing.
  - `pullrequest.LifecycleService.Refresh`: only when it saved a status.
    Clients refresh statuses after every reload, so publishing otherwise
    would make them reload forever.
  - `sync.Service`: `ProcessNotification` (the sync job), `RefreshSubjectData`,
    and `EnrichNotificationBatch` when it enriched any.
  - Job handlers: rule application when it changed a notification, rules
    applied to one notification when one matched, sync-older when it moved
    the sync window back, and cleanup (scheduled or `POST /user/cleanup`)
    when it deleted notifications, including a cleanup that fails after
    deleting some.
  - Reads never publish. Writes may publish when the stored value didn't
    actually change (for example archiving an archived notification), where
    detecting that would cost an extra read.
- **Tests.** `internal/api/publish_test.go` builds the API with
  `app.NewCore` on the real router, SQLite store and notifier, and requests
  every write route in `contract.Routes` (it fails on a new write route
  until a test requests it or lists why not; the GitHub token, OAuth and
  restart routes are listed). Each must publish exactly once and reach the
  stream as one event; reads, unchanged and cached PR status refreshes,
  rejected writes, writes that match nothing and the non-display settings
  must publish nothing. `internal/app` tests check the publisher is
  required and reaches the services. Service tests (`core/pullrequest`,
  `sync`, `jobs/handlers`) cover the publish conditions with
  `changetest.Recorder`.

Still open after `change-events-port`: the services' own constructors keep
the publisher optional (`WithChanges`, defaulting to `Discard`) so their
unit tests stay small. Production and the test harnesses build through
`app.NewCore`, which requires it; code that builds a publishing service
directly must remember `WithChanges`.

## Consequences

- Core logic becomes testable with small fakes instead of full store and
  client mocks.
- Adding or changing a client (or replacing SQLite or GitHub access) touches
  one adapter and, if needed, the contract.
- More types and mapping code: domain entities duplicate some row fields.
- During migration, the allowlist documented the remaining debt explicitly;
  it's now empty.
