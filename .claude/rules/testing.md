---
paths:
  - "backend/**/*_test.go"
  - "frontend/src/**/*.test.{ts,tsx}"
---

# Testing Conventions

<!--
  EXAMPLE: a path-scoped rule that spans both stacks.
  It loads when Claude works with a Go or a frontend test file, and stays
  out of context otherwise.
-->

## Both stacks

- Name tests by behavior: "returns 404 for a missing task", not "test update 2".
- Follow Arrange / Act / Assert, separated by blank lines.
- Mock only at system boundaries (the database, the network). Never mock the
  unit under test.
- Every bug fix comes with a regression test that fails without the fix.

## Go (`backend/`)

- Table-driven tests with `t.Run(tt.name, …)`; standard `testing` package only,
  no assertion libraries.
- Test handlers through `NewRouter` with `httptest` and `task.NewMemoryStore()`.
  Don't start a real server or database in unit tests.
- Use `t.Helper()` in helpers and `t.Context()` for contexts.
- Run: `make test-backend`, or one package with `go test ./internal/api/`.

## Frontend (`frontend/`)

- Vitest + Testing Library. Import `describe`/`it`/`expect`/`vi` from `vitest`
  explicitly (globals are off).
- Query by role or label (`getByRole('button', { name: 'Add' })`), not by
  CSS class or test id.
- Simulate users with `userEvent`, not `fireEvent`.
- Mock `fetch` with `vi.stubGlobal` in API tests; mock props with `vi.fn()` in
  component tests.
- Place tests next to the file: `TaskForm.tsx` → `TaskForm.test.tsx`.
- Run: `make test-frontend`, or one file with `npx vitest run src/components/TaskForm.test.tsx`.
