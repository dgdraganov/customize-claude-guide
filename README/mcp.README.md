# MCP servers — `.mcp.json`

## What is MCP?

The **Model Context Protocol (MCP)** is an open standard for connecting Claude
to external tools and data: databases, GitHub, issue trackers, browsers,
internal APIs. An MCP server exposes three kinds of things:

| Kind | What Claude gets | How you use it |
|---|---|---|
| **Tools** | Functions Claude can call (`execute_sql`, `create_issue`, …) | Claude calls them when a task needs them |
| **Resources** | Data you can attach to a prompt | Type `@` and pick one, e.g. `@github:issue://123` |
| **Prompts** | Ready-made prompts | Run them as slash commands: `/mcp__server__prompt` |

Rules and skills tell Claude *how* to work. MCP servers give it *new
abilities*. In this repo, the `postgres` server lets Claude look at the real
database schema and data instead of guessing from Go code.

## When to use an MCP server

- ✅ Claude needs live data it can't read from files: a database, tickets, logs, metrics
- ✅ You want structured access to a service instead of hand-written `curl` or CLI calls
- ✅ The whole team should share the same integration (commit `.mcp.json`)
- ❌ A command-line tool already does the job well (`gh`, `kubectl`). Allow it in
  `permissions.allow` instead; it's simpler and costs no context
- ❌ You don't trust the server. MCP servers run code on your machine, and
  their output goes straight into Claude's context

## Where servers are configured

| Scope | Stored in | Shared? | Use for |
|---|---|---|---|
| **local** (default) | `~/.claude.json`, under this project's path | ❌ Just you, this project | Personal servers or ones with your own credentials |
| **project** | `.mcp.json` at the repo root | ✅ Committed to git | Servers the whole team needs (this repo's `postgres`) |
| **user** | `~/.claude.json` | ❌ Just you, all projects | Tools you use everywhere |

When the same server name appears in several scopes, **local > project > user**
wins (then plugin servers and claude.ai connectors). The whole entry is used;
fields aren't merged across scopes.

## `.mcp.json` in this repo, explained

```jsonc
{
  "mcpServers": {
    // The server name. Tools appear as mcp__postgres__<tool>.
    "postgres": {
      // No "type" = a stdio server: Claude Code starts this process and talks
      // to it over stdin/stdout. Docker is already a project requirement, so
      // nobody has to install Python for the server.
      "command": "docker",
      "args": [
        "run", "-i", "--rm",            // interactive, removed on exit
        "-e", "DATABASE_URI",           // pass the variable below into the container
        "crystaldba/postgres-mcp",      // https://github.com/crystaldba/postgres-mcp
        "--access-mode=restricted"      // read-only transactions, time-limited queries
      ],
      "env": {
        // ${VAR:-default}: use your DATABASE_URL if it's set, otherwise the
        // Docker Compose database. No secrets are committed.
        "DATABASE_URI": "${DATABASE_URL:-postgresql://acme:acme@localhost:5433/acme_tasks?sslmode=disable}"
      }
    }
  }
}
```

The container reaches the database on your machine: the image maps
`localhost` to the Docker host automatically (`host.docker.internal` on
macOS/Windows, the bridge address on Linux).

### Why `restricted` mode?

Claude should *read* the database, never change it. Schema changes go
through migrations (see `.claude/rules/backend/migrations.md`), and data
changes go through the API. `restricted` runs every query in a read-only
transaction and rejects `COMMIT`/`ROLLBACK`, so the transaction can't be
escaped. It doesn't hide data, though: Claude can read anything the database
user can read. Never point it at production with a powerful user.

### Tools this server provides

| Tool | What it does |
|---|---|
| `list_schemas` | Lists schemas |
| `list_objects` | Lists tables, views, sequences and extensions in a schema |
| `get_object_details` | Columns, constraints and indexes of a table |
| `execute_sql` | Runs SQL (read-only in restricted mode) |
| `explain_query` | Shows a query plan, optionally with hypothetical indexes |
| `get_top_queries` | Slowest queries (needs `pg_stat_statements`) |
| `analyze_db_health` | Index, vacuum, connection and cache health checks |
| `analyze_workload_indexes`, `analyze_query_indexes` | Index recommendations |

### How it ties into the other files

| File | Role |
|---|---|
| `.claude/settings.json` | `"enabledMcpjsonServers": ["postgres"]` pre-approves the server for the team, so nobody gets the approval prompt |
| `.claude/settings.json` (suggested) | Allow the read-only inspection tools without prompts, and leave `execute_sql` prompting (see below) |
| Your shell / `.claude/settings.local.json` | A `DATABASE_URL` you export replaces the default in `${DATABASE_URL:-…}`; with none set, the server uses the Docker Compose database |
| `CLAUDE.md` | Tells Claude to inspect the database through this server instead of `psql` |

Suggested permission rules for `.claude/settings.json`:

```json
"allow": [
  "mcp__postgres__list_schemas",
  "mcp__postgres__list_objects",
  "mcp__postgres__get_object_details",
  "mcp__postgres__explain_query"
]
```

## File format

The root key is always `mcpServers`, with one entry per server name.

### Server types

| Type | When | Fields |
|---|---|---|
| stdio (omit `type`) | A local process | `command`, `args`, `env`, `timeout` |
| `"http"` | A remote server (recommended for remote) | `url`, `headers`, `headersHelper`, `timeout`, `alwaysLoad` |
| `"sse"` | Older remote servers (deprecated) | `url`, `headers` |
| `"ws"` | WebSocket servers | `url`, `headers`, `headersHelper`, `timeout`, `alwaysLoad` |

An entry with a `url` but no `type` is an error: Claude Code treats it as
stdio and skips it. Always write `"type": "http"` for remote servers.

```json
{
  "mcpServers": {
    "local-tool": {
      "command": "npx",
      "args": ["-y", "some-mcp-server"],
      "env": { "API_KEY": "${SOME_API_KEY}" }
    },
    "remote-api": {
      "type": "http",
      "url": "${API_BASE_URL:-https://api.example.com}/mcp",
      "headers": { "Authorization": "Bearer ${API_TOKEN}" }
    }
  }
}
```

### Environment variables

`${VAR}` and `${VAR:-default}` work in `command`, `args`, `env`, `url` and
`headers`. Use them to keep secrets out of the committed file.

- An unset variable with no default triggers a warning in `/mcp` and
  `claude mcp list`, and the literal `${VAR}` text is passed through.
- A variable set to an empty string counts as set, so the default isn't used.

## Approval and trust

Servers from `.mcp.json` can run any command, so Claude Code asks each person
to approve them the first time. Settings change that:

| Setting | Effect |
|---|---|
| `enabledMcpjsonServers: ["postgres"]` | Approve these servers |
| `enableAllProjectMcpServers: true` | Approve every server in `.mcp.json` |
| `disabledMcpjsonServers: ["postgres"]` | Reject these servers, in any settings file |

Approvals in a committed `.claude/settings.json` only count after you trust
the folder. Run `claude mcp reset-project-choices` to be asked again.

## Managing servers

```bash
# Add servers (writes the config for you)
claude mcp add --scope project postgres -- docker run -i --rm -e DATABASE_URI crystaldba/postgres-mcp --access-mode=restricted
claude mcp add --transport http --scope user notion https://mcp.notion.com/mcp
claude mcp add-json my-server '{"command":"node","args":["server.js"]}'

claude mcp list                      # all servers and their status
claude mcp get postgres              # one server's details
claude mcp remove postgres
claude mcp login <name>              # OAuth sign-in for remote servers
claude mcp reset-project-choices
```

Inside a session, `/mcp` shows each server's status and tools, and lets you
reconnect, disable or sign in.

## Using MCP in a session

- **Tools** are named `mcp__<server>__<tool>`, e.g. `mcp__postgres__execute_sql`.
  Use these names in permission rules and hook matchers (`"matcher": "mcp__postgres__.*"`).
- **Permission rules:** `mcp__postgres__list_objects` (one tool),
  `mcp__postgres` (every tool from the server).
- **Resources:** type `@` to see them next to files, e.g. `@server:protocol://path`.
- **Prompts:** listed in the `/` menu as `/server:prompt (MCP)`; you can also type `/mcp__server__prompt`.
- **Tool search:** MCP tool definitions are loaded on demand by default, so
  adding servers costs little context. Set `"alwaysLoad": true` on a server
  whose tools Claude needs on every turn.

### Limits and timeouts

| Variable | Default | What it controls |
|---|---|---|
| `MCP_TIMEOUT` | — | How long to wait for a server to start (ms) |
| `MCP_TOOL_TIMEOUT` | very long | Wall-clock limit for one tool call (ms); per-server `timeout` overrides it |
| `MAX_MCP_OUTPUT_TOKENS` | — | Maximum output tokens from one tool call. A warning shows above 10,000 tokens |

## Best practices

- **Commit `.mcp.json`** for servers the team needs, and pre-approve them with
  `enabledMcpjsonServers` in `.claude/settings.json`.
- **Never commit secrets.** Use `${VAR}` and set the value in your shell or in
  `.claude/settings.local.json`.
- **Give servers the least access possible:** read-only modes, read-only
  database users, narrowly scoped tokens.
- **Pin versions** in real projects (an image tag or digest, or an exact npm
  version) so a server update can't change behavior silently.
- **Only use servers you trust.** Their output enters Claude's context, which
  makes them a path for prompt injection.
- **Allow read-only tools** in `permissions.allow` and keep tools with side
  effects prompting.

Official docs: https://code.claude.com/docs/en/mcp
