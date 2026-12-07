# Backend (Go API)

<!--
  EXAMPLE: a nested CLAUDE.md.
  Claude Code doesn't load this at startup. It loads it the first time
  Claude reads, writes or edits a file under backend/, so frontend-only
  sessions don't pay for it.
  Nested CLAUDE.md vs. path-scoped rules:
  - this file: how this part of the repo works (layout, commands, flow, gotchas)
  - .claude/rules/backend/*.md: the conventions code must follow
  Keep them from repeating each other.
-->

## Layout

| Path | What's there |
|---|---|
| `cmd/server/main.go` | Starts the HTTP server, graceful shutdown on Ctrl+C |
| `cmd/migrate/main.go` | Applies pending migrations, then exits |
| `internal/config` | Reads `ADDR` (default `:8080`) and `DATABASE_URL` from the environment |
| `internal/api` | Router (`router.go`), task handlers (`tasks.go`), JSON helpers (`respond.go`) |
| `internal/task` | `Task`, `Patch`, `NormalizeTitle`, the `Store` interface, `PostgresStore`, `MemoryStore` |
| `internal/db` | `Connect`, `Migrate`, and the embedded `migrations/*.sql` |

## How a request flows

`NewRouter` (Go 1.22 method + path patterns) → handler in `tasks.go` →
`decodeJSON` / `parseID` / `task.NormalizeTitle` → `task.Store` →
`writeJSON` or `writeError`. Every request is logged by `logRequests` with
its method, path, status and duration.

## Commands

Run these from `backend/` (or use the `make` targets from the root):

- `go test ./...`: all tests. They use `MemoryStore`, so no database is needed
- `go test ./internal/api/ -run TestCreateTask -v`: one test, verbose
- `go vet ./...` and `gofmt -l .`: what `make lint` checks
- `go run ./cmd/server`: needs `DATABASE_URL` set; prefer `make backend` from
  the root, which loads `.env`

## Gotchas

- The server exits immediately with `DATABASE_URL is required` when started
  without `.env`; run it through `make`, or export the variable first.
- `Migrate` tracks applied files by name in `schema_migrations`. Renaming an
  applied migration makes it run again.
- `List` returns `[]` (not `null`) for no tasks. The handler converts a nil
  slice; keep that when adding list endpoints, the frontend expects an array.
- `PostgresStore` scans columns in the order of the `taskColumns` constant,
  and `RowToStructByPos` relies on the field order of `Task`. Change both
  together.
- `go.mod` requires Go 1.25 because of `pgx`; don't lower it.
