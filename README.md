# customize-claude-guide

An example project that shows **how to customize Claude Code's behavior inside a
repository**. It's a small but real web app, a to-do list with a Go backend and
a React + TypeScript frontend, set up with every file Claude Code reads from a
project. Each file has comments explaining what it does.

Clone it, look around, and copy the pieces you need into your own projects.

## The app: Acme Tasks

| Part | Stack |
|---|---|
| Backend | Go standard library (`net/http`, `log/slog`), PostgreSQL via `pgx`, embedded SQL migrations |
| Frontend | React 19, TypeScript, Vite |
| Database | PostgreSQL 17 in Docker Compose |
| Tests | Go `testing` + `httptest`, Vitest + Testing Library |

API: `GET /api/tasks`, `POST /api/tasks`, `PATCH /api/tasks/{id}`,
`DELETE /api/tasks/{id}`, `GET /api/health`.

### Run it

Requires Go 1.25+, Node 22+ and Docker.

```bash
make setup     # install dependencies, create .env from .env.example
make db-up     # start Postgres (host port 5433)
make migrate   # create the tables
make dev       # API on :8080, frontend on http://localhost:5173
```

`make test` runs all tests and `make lint` runs all linters.

## What's in here

```
.
├── CLAUDE.md                     # Project instructions, loaded every session
├── CLAUDE.local.md               # Your personal project instructions (git-ignored)
├── .mcp.json                     # MCP servers shared with the team (read-only Postgres)
├── .claude/
│   ├── settings.json             # Team settings: permissions, env, hooks
│   ├── settings.local.json       # Your personal settings (git-ignored)
│   ├── rules/                    # Topic-based instructions
│   │   ├── general.md            #   always loaded: API contract, dependencies
│   │   ├── testing.md            #   loaded for Go and frontend test files
│   │   ├── backend/
│   │   │   ├── go.md             #   loaded for backend/**/*.go
│   │   │   └── migrations.md     #   loaded for migration files
│   │   └── frontend/
│   │       └── react.md          #   loaded for frontend/src/**/*.{ts,tsx}
│   ├── agents/                   # Subagents: specialists with their own context and tools
│   │   ├── code-reviewer.md      #   read-only review of uncommitted changes
│   │   └── db-analyst.md         #   answers database questions via the MCP server
│   ├── output-styles/            # How Claude responds: role, tone, format
│   │   ├── go-for-ts-devs.md     #   explains Go through TypeScript comparisons
│   │   └── docs-writer.md        #   technical writer for the guides
│   ├── skills/                   # Reusable workflows, also /slash-commands
│   │   ├── write-commit-message/ #   Claude can use it on its own
│   │   └── new-api-endpoint/     #   runs only when you type the command
│   └── hooks/                    # Scripts that settings.json runs automatically
│       ├── session-context.sh    #   branch, commits, database status at startup
│       ├── block-dangerous-bash.sh  # blocks rm -rf, DROP TABLE, force push, …
│       └── format-file.sh        #   gofmt / Prettier after every edit
├── backend/                      # Go API
│   └── CLAUDE.md                 #   loaded when Claude works in backend/
├── frontend/                     # React app
│   └── CLAUDE.md                 #   loaded when Claude works in frontend/
├── docker-compose.yml            # Postgres
├── Makefile                      # One entry point for every command
└── README/                       # One guide per building block
    ├── rules.README.md
    ├── skills.README.md
    ├── settings.README.md        #   settings, permissions and hooks
    ├── mcp.README.md
    ├── agents.README.md
    └── output-styles.README.md
```

## How each customization serves this app

| Customization | The real problem it solves here |
|---|---|
| `CLAUDE.md` | Claude learns the `make` commands, the layout and the non-obvious rules (Postgres runs on port 5433, migrations are append-only) without exploring |
| `backend/CLAUDE.md`, `frontend/CLAUDE.md` | Each half of the repo explains its own layout, commands and gotchas, and only loads when Claude works there |
| `CLAUDE.local.md` | Personal notes: another Postgres on port 5432 must not be touched, "I commit myself", keep the guides in sync |
| `rules/general.md` | The Go structs and the TypeScript types must stay in sync, so changing one means changing both |
| `rules/backend/go.md` | Handlers must go through `task.Store`, never SQL, and every store method needs a Postgres **and** an in-memory version |
| `rules/backend/migrations.md` | Editing an applied migration silently breaks other people's databases. This rule only loads when a migration file is touched |
| `rules/frontend/react.md` | Components never call `fetch`, and every button needs an accessible name, because the tests query by role |
| `rules/testing.md` | Two test stacks, one set of conventions: table-driven Go tests, Testing Library queries by role |
| `/new-api-endpoint` | Adding an endpoint touches 6+ files across both stacks. The skill walks through them in order |
| `write-commit-message` | Consistent Conventional Commits messages, using only read-only git commands |
| `code-reviewer` subagent | Reviews the diff with fresh eyes and no edit tools, against this project's real risks (Go/TS contract drift, edited migrations) |
| `db-analyst` subagent | Answers data and performance questions through the read-only MCP server, keeping long query results out of the main conversation |
| `permissions.allow` | `make test`, `go test` and `npm run lint` run without prompts |
| `permissions.ask` | `make migrate` changes the database and `go get` / `npm install` add dependencies, so Claude asks first |
| `permissions.deny` | `.env` holds the database URL, and lockfiles must only change through `go mod` / `npm` |
| `attribution.commit` | Commits carry no `Co-Authored-By: Claude` trailer. The `write-commit-message` skill says the same, but only the setting covers every commit |
| `session-context.sh` hook | Claude knows at startup whether Postgres is running, so it doesn't start a backend that can't connect |
| `block-dangerous-bash.sh` hook | Blocks `DROP TABLE` and `docker compose down -v`, which would wipe the local database |
| `format-file.sh` hook | Every Go file is gofmt'ed and every TS file Prettier'd, so `make lint` stays green |
| `Go for TS devs` output style | Frontend developers working on the Go API get each Go idiom explained in TypeScript terms |
| `Docs writer` output style | Turns Claude into the technical writer for the guides in `README/` |
| `.mcp.json` (`postgres`) | Claude reads the real schema and data through a read-only server instead of guessing from Go code or running `psql` |
| `settings.local.json` | Your own `DATABASE_URL`, Docker permissions, model and notifications |

## The building blocks

| File / folder | What it's for | Loaded | Shared with the team? |
|---|---|---|---|
| `CLAUDE.md` | Project overview, key commands, things Claude can't guess | Every session | ✅ Committed |
| `CLAUDE.local.md` | Personal notes for this project | Every session | ❌ Git-ignored |
| `backend/CLAUDE.md`, `frontend/CLAUDE.md` | Instructions for one part of the repo | When Claude reads or edits a file in that folder | ✅ Committed |
| `.claude/rules/` | Focused standing instructions, optionally scoped to file paths | Every session, or when matching files are used | ✅ Committed |
| `.claude/skills/` | Step-by-step workflows Claude runs on demand | When invoked, by you or by Claude | ✅ Committed |
| `.claude/agents/` | Subagents with their own context, tools and model | Only their description, until Claude delegates | ✅ Committed |
| `.claude/output-styles/` | Session-wide role, tone and response format | The selected style, every message | ✅ Committed (the choice itself is personal) |
| `.claude/settings.json` | Enforced configuration: permissions, env, hooks, MCP servers | Every session | ✅ Committed |
| `.claude/settings.local.json` | Personal overrides: model, extra permissions, notifications | Every session | ❌ Git-ignored |
| `.claude/hooks/` | Scripts that hooks in the settings files run | When their hook event fires | ✅ Committed |
| `.mcp.json` | MCP servers: tools and data from outside the repo | At startup, after approval | ✅ Committed |

### Instructions vs. configuration

- **Instructions** (`CLAUDE.md` files, rules, skills, subagents, output styles) are
  Markdown that Claude *reads*. They guide its behavior, but Claude
  interprets them.
- **Configuration** (settings files and hooks) is JSON and scripts that Claude
  Code *enforces*. A `deny` rule or a blocking hook works no matter what
  Claude decides.

**Rule of thumb:** if something must *always* or *never* happen, use settings
or a hook. If it's guidance, write it as an instruction.

### Which one should I use?

| I want to… | Use |
|---|---|
| Tell Claude how to build, test and navigate the project | `CLAUDE.md` |
| Add instructions just for myself | `CLAUDE.local.md` |
| Describe one part of the repo (its layout, commands, gotchas) | A nested `CLAUDE.md` in that folder |
| Keep coding conventions organized by topic | A rule in `.claude/rules/` |
| Apply conventions only to some files (tests, API, frontend) | A rule with `paths:` |
| Package a repeatable workflow or a `/command` | A skill in `.claude/skills/` |
| Hand off self-contained work with its own tools and fresh context | A subagent in `.claude/agents/` |
| Let Claude run safe commands without asking | `permissions.allow` in settings |
| Block access to secrets or dangerous commands | `permissions.deny` in settings |
| Run a script automatically (format, check, notify) | A hook in settings |
| Change my model, notifications or status line | `.claude/settings.local.json` |
| Change how Claude talks for a whole session | An output style, picked with `/output-style` |
| Give Claude access to a database, tracker or other service | An MCP server in `.mcp.json` |

### Shared vs. personal

| | Team (committed) | Personal (git-ignored) | All your projects |
|---|---|---|---|
| Instructions | `CLAUDE.md` | `CLAUDE.local.md` | `~/.claude/CLAUDE.md` |
| Settings | `.claude/settings.json` | `.claude/settings.local.json` | `~/.claude/settings.json` |
| Rules | `.claude/rules/` | — | `~/.claude/rules/` |
| Skills | `.claude/skills/` | — | `~/.claude/skills/` |
| Subagents | `.claude/agents/` | — | `~/.claude/agents/` |
| Output styles | `.claude/output-styles/` | Selected style in `settings.local.json` | `~/.claude/output-styles/` |

The two `.local` files are listed in [`.gitignore`](.gitignore). In this repo
they're force-added (`git add -f`) so you can see them. In a real project,
keep them out of git.

## Guides

- **[rules.README.md](README/rules.README.md)**: always-on vs. path-scoped rules,
  glob patterns, where rules live.
- **[skills.README.md](README/skills.README.md)**: how skills are triggered, every
  frontmatter field, `$ARGUMENTS` and other substitutions.
- **[settings.README.md](README/settings.README.md)**: both settings files
  explained line by line, permission rules, all hook types and events, and
  other common settings.
- **[mcp.README.md](README/mcp.README.md)**: what MCP servers are, scopes, the
  `.mcp.json` format, approval, and this repo's read-only Postgres server.
- **[agents.README.md](README/agents.README.md)**: subagents vs. skills, every
  frontmatter field, and why code review is a subagent here.
- **[output-styles.README.md](README/output-styles.README.md)**: built-in and
  custom styles, `keep-coding-instructions`, and how to pick one.

## Try it

Start Claude Code from the repository root (not with `/cd` from another
folder, or the hooks can't find their scripts):

```bash
cd customize-claude-guide
claude
```

1. **Startup hook:** ask *"is the database running?"*. Claude already knows
   from `session-context.sh`.
2. **Path-scoped rules:** ask Claude to add a `dueDate` field to tasks. When
   it opens a migration, `migrations.md` loads; when it edits Go and TSX
   files, `go.md` and `react.md` load. Run `/memory` to see which are active.
3. **Skill:** run `/new-api-endpoint GET /api/tasks/{id}` and watch it go
   from store to handler to tests to the frontend client.
4. **Permissions:** ask Claude to show the contents of `.env`. The `deny`
   rule blocks it. Ask it to run `make migrate`, and it has to ask you first.
5. **Blocking hook:** ask Claude to "drop the tasks table with psql". The
   `PreToolUse` hook stops the command and tells Claude why.
6. **Format hook:** ask for a small Go change and check `git diff`: the
   file is already gofmt-formatted.
7. **MCP server:** ask *"what columns does the tasks table have, and how many
   tasks are done?"*. Claude answers through the read-only `postgres` server
   (run `make db-up` first). `/mcp` shows the server and its tools.
8. **Subagents:** after a change, ask *"review my changes"*. Claude hands
   the diff to `code-reviewer` and gets back only the findings. Ask a data
   question and it goes to `db-analyst`. `/tasks` shows them running.
9. **Nested `CLAUDE.md`:** ask about the frontend's proxy setup, then run
   `/memory`: `frontend/CLAUDE.md` is listed once Claude has opened a file there.
10. **Output style:** run `/output-style`, pick **Go for TS devs**, and ask for
    a backend change. The reply ends with a `◆ Go ↔ TS` block.
11. **Inspect:** `/permissions` shows the active rules and `/hooks` the
    configured hooks.

Claude Code asks you to trust the folder the first time. Hooks and `allow`
rules from committed files only take effect after you accept.

## Official docs

- Memory, CLAUDE.md and rules: https://code.claude.com/docs/en/memory
- Skills: https://code.claude.com/docs/en/skills
- Settings: https://code.claude.com/docs/en/settings
- Hooks: https://code.claude.com/docs/en/hooks
- MCP: https://code.claude.com/docs/en/mcp
- Subagents: https://code.claude.com/docs/en/sub-agents
- Output styles: https://code.claude.com/docs/en/output-styles
