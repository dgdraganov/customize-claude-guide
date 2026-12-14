---
name: new-api-endpoint
description: Adds a new endpoint to the Go API end to end, from store method and handler to tests and the frontend client function.
argument-hint: <METHOD> <path>   e.g. GET /api/tasks/{id}
disable-model-invocation: false
user-invocable: true
---

<!--
   EXAMPLE: a user-invoked skill with arguments and a supporting file.
   - `disable-model-invocation: true` means Claude never triggers this on its
   own; it runs only when the user types /new-api-endpoint. Use this for
   workflows that touch many files and that you want to start deliberately.
   - `argument-hint` is shown in the slash-command autocomplete.
   - $ARGUMENTS is replaced with whatever the user types after the command.
   - Skills can bundle extra files: handler_template.md lives next to this
   SKILL.md and is read only when the skill runs.
-->

# Add an API Endpoint

Add this endpoint: **$ARGUMENTS**

1. **Understand the request.** Parse the HTTP method and path from the
   arguments (Go 1.22+ pattern syntax, e.g. `GET /api/tasks/{id}`). If either
   is missing, or the purpose of the endpoint is unclear, ask before writing code.

2. **Store layer** (`backend/internal/task/`), only if new data access is needed:
   - Add the method to the `Store` interface in `task.go`.
   - Implement it in `postgres.go` (return `ErrNotFound` for missing rows).
   - Implement it in `memory.go` so handler tests can use it.

3. **Handler** (`backend/internal/api/tasks.go`, or a new `<resource>.go`):
   - Follow the structure in [handler_template.md](handler_template.md).
   - Validate input before calling the store; use `parseID`, `decodeJSON`,
      `writeJSON`, `writeError` and `serverError` from the existing code.

4. **Route.** Register it in `NewRouter` in `backend/internal/api/router.go`.

5. **Backend tests.** Add a table-driven test in the matching `_test.go` file
   covering: the success case, invalid input (400), and a missing resource
   (404) when the path has an `{id}`.

6. **Frontend client.** Add a typed function to `frontend/src/api/tasks.ts`
   (and types to `frontend/src/types.ts` if the shape is new), plus a test in
   `frontend/src/api/tasks.test.ts`.

7. **Verify.** Run `make test` and `make lint`, fix any failures, and
   summarize the files you changed.
