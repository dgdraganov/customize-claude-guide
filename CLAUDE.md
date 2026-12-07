# Acme Tasks

A small to-do app: a Go REST API backed by PostgreSQL, and a React +
TypeScript frontend built with Vite.

<!--
  EXAMPLE: the root CLAUDE.md.
  It's loaded into every session, so keep it short and high-signal:
  what the project is, how to build/test it, and anything Claude can't
  figure out on its own. Detailed conventions go in .claude/rules/,
  and repeatable procedures go in .claude/skills/.
  Commit this file so the whole team shares it.
-->

## Commands

Run everything from the repository root:

- `make setup`: install Go and npm dependencies, create `.env`
- `make db-up`: start Postgres in Docker (host port 5433)
- `make migrate`: apply database migrations
- `make dev`: run the API on http://localhost:8080 and the frontend on http://localhost:5173
- `make test`: all tests (`make test-backend` / `make test-frontend` for one side)
- `make lint`: `go vet` + gofmt check, ESLint + Prettier check
- `make fmt`: format all code

## Layout

- `backend/`: Go API (module `example.com/acme-tasks`)
- `frontend/`: React + TypeScript app (Vite)
- `docker-compose.yml`: Postgres for local development

Each part has its own `CLAUDE.md` (`backend/CLAUDE.md`, `frontend/CLAUDE.md`)
with its layout, commands and gotchas. They load automatically when you work
on files in that folder.

## Important

- The backend needs `DATABASE_URL`. Locally it comes from `.env` (loaded by the
  Makefile). Never read or print `.env`; `.env.example` shows the format.
- Never change an existing migration; add a new numbered file.
- Ask before adding dependencies or running `make migrate`.

## More context

- Conventions: `.claude/rules/` (Go, React, migrations and test rules load
  automatically when you work on matching files)
- Adding an endpoint end to end: `/new-api-endpoint <METHOD> <path>`
- Reviewing: after finishing a feature or fix, have the `code-reviewer`
  subagent review the changes before suggesting a commit.
- Inspecting the database: use the `postgres` MCP server (read-only,
  `mcp__postgres__*` tools) instead of running `psql`. Check the real schema
  with it before writing queries or migrations. For longer data or
  performance questions, delegate to the `db-analyst` subagent.

<!-- @imports pull another file's contents into this one: -->
See @README.md for how this repository is used as a Claude Code customization guide.
