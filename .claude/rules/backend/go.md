---
paths:
  - "backend/**/*.go"
---

# Go Backend Conventions

<!--
  EXAMPLE: a path-scoped rule in a subdirectory.
  Claude only loads it when it reads or edits a Go file in backend/.
  Rules are discovered recursively, so rules/backend/ and rules/frontend/
  keep each part of the stack separate.
-->

- Use the standard library first: `net/http` routing (`mux.HandleFunc("GET /api/tasks/{id}", …)`),
  `log/slog` for logging, `encoding/json`. The only third-party dependency is `pgx`.
- Layering:
  - `internal/api`: HTTP handlers. They validate input and call a `task.Store`.
    They never import `pgx` or run SQL.
  - `internal/task`: domain types, validation and the `Store` interface with
    its Postgres and in-memory implementations.
  - `internal/config`: the **only** place that reads environment variables.
- Every new `Store` method must be implemented in **both** `PostgresStore`
  and `MemoryStore` (the in-memory one is used by handler tests).
- Wrap errors with context: `fmt.Errorf("update task %d: %w", id, err)`.
  Compare with `errors.Is`, never by string.
- Return `task.ErrNotFound` from stores for missing rows; handlers map it to 404.
- Pass `r.Context()` through to every store call.
- Use the response helpers in `internal/api/respond.go` (`writeJSON`,
  `writeError`, `decodeJSON`, `serverError`) instead of writing responses by hand.
- Exported identifiers get a doc comment that starts with their name.
- Code must pass `go vet` and be `gofmt`-formatted (a hook formats files automatically).
