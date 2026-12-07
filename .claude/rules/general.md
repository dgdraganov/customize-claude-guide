# General Conventions

<!--
  EXAMPLE: an always-on rule.
  Files in .claude/rules/ WITHOUT `paths` frontmatter are loaded into context
  at the start of every session, just like CLAUDE.md. Use them for
  conventions that apply to the whole repository.
-->

## API contract

- The Go backend and the React frontend share one contract. When you change a
  request or response shape, update **both** `backend/internal/task/task.go`
  and `frontend/src/types.ts` in the same change.
- JSON fields use `camelCase` (`createdAt`, not `created_at`).
- Every error response has the shape `{"error": "<message>"}`, with a correct
  status code: 400 invalid input, 404 missing resource, 500 everything else.
- Never expose internal error details to the client; log them on the server.

## Dependencies

- Ask before adding a dependency to `backend/go.mod` or `frontend/package.json`.
  The standard library (Go) and the existing packages (React) cover most needs.
- Never edit `go.sum` or `package-lock.json` by hand; let `go mod tidy` and
  `npm install` update them.

## Before finishing a task

- Run `make lint` and `make test`, and fix anything that fails.
- Keep changes focused: don't reformat or refactor unrelated code.
