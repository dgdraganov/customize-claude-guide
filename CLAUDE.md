# Acme Tasks API

REST API for a task-management app, built with TypeScript, Express, PostgreSQL and Vitest.

<!--
  EXAMPLE: the root CLAUDE.md.
  It's loaded into every session, so keep it short and high-signal:
  what the project is, how to build/test it, and anything Claude can't
  figure out on its own. Detailed conventions go in .claude/rules/,
  and repeatable procedures go in .claude/skills/.
  Commit this file so the whole team shares it.
-->

## Commands

- `npm install`: install dependencies
- `npm run dev`: start the dev server on http://localhost:3000
- `npm test`: run all tests. Run one file with `npx vitest run <file>`
- `npm run lint`: ESLint + Prettier check. Run it before finishing a task
- `npm run db:migrate`: apply database migrations

## Architecture

- `src/routes/`: one folder per resource, one file per handler
- `src/services/`: business logic. Routes call services, never the database directly
- `src/db/`: Drizzle schema and migrations
- `src/lib/`: shared utilities (logging, errors, config)

## Important

- Never edit files in `src/db/migrations/` by hand. Generate them with `npm run db:generate`.
- Config comes from environment variables via `src/lib/config.ts`. Never read `process.env` elsewhere.
- Ask before adding a new dependency.

## More context

- Coding style and testing conventions: `.claude/rules/` (loaded automatically)
- Scaffolding new endpoints: `/new-api-endpoint`

<!-- @imports pull another file's contents into this one: -->
See @README.md for the project overview.
