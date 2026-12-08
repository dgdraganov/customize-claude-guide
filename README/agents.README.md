# Subagents — `.claude/agents/`

## What are subagents?

A subagent is a specialist Claude can hand a task to. Each one is a Markdown
file: YAML frontmatter for its configuration, then its own system prompt.

When Claude delegates to a subagent, the subagent:

- starts with a **fresh context**: its own system prompt, the task message,
  `CLAUDE.md` and a git status snapshot, but **not** your conversation;
- works with **its own tool set and model**, which you define;
- returns **only its final answer** to the main conversation. Everything it
  read and ran along the way stays in its own context.

```
main conversation ──"review my changes"──▶ code-reviewer (fresh context, read-only tools)
        ▲                                        │ git diff, reads 12 files, runs tests…
        └──────────── findings only ◀────────────┘
```

## Subagent, skill or main conversation?

| Use… | When | Example |
|---|---|---|
| **Main conversation** | Back-and-forth work, quick changes, phases that share a lot of context | Iterating on a UI tweak |
| **Skill** | A reusable procedure that should run *in* the current conversation, with its context | `/new-api-endpoint`: builds on what you've been discussing |
| **Subagent** | Self-contained work that produces a lot of output, needs restricted tools, or benefits from a fresh perspective | `code-reviewer`, `db-analyst` |

### Why is code review a subagent here, and not a skill?

- **Fresh eyes.** A skill runs in the conversation that wrote the code,
  with all of its assumptions. The subagent sees only the diff and the
  project rules, like a reviewer who wasn't in the room.
- **Enforced read-only access.** `tools: Read, Grep, Glob, Bash` leaves out
  Edit and Write, so the reviewer can't change code. A skill's
  `allowed-tools` only *pre-approves* tools; it doesn't take others away.
- **Clean main context.** The diff, the files it reads and the test output
  stay in the subagent. You get a short list of findings.

A skill is still the better fit when you want a checklist applied
interactively, discussing each point as you go. The two also combine: a
skill can run in a subagent with `context: fork`, and a subagent can preload
skills with the `skills` field.

## Where subagents live

| Priority | Location | Scope |
|---|---|---|
| 1 (highest) | Managed settings | Organization |
| 2 | `claude --agents '<json>'` | This session only |
| 3 | `.claude/agents/` | This project (commit it) |
| 4 | `~/.claude/agents/` | All your projects |
| 5 | A plugin's `agents/` folder | Where the plugin is enabled |

- Folders are scanned recursively, but only the `name` field identifies a
  subagent. The file name doesn't matter; keep names unique.
- A file without a `name`, or without a `description`, is skipped (treated
  as documentation), so a README inside `.claude/agents/` would be harmless.
  This repo still keeps all guides at the root for consistency.

## How subagents are invoked

| Way | Example |
|---|---|
| **Automatically** | Claude reads each `description` and delegates when one fits. "Use proactively" in the description encourages it |
| **By asking** | *"Use the code-reviewer subagent to check my changes"* |
| **@-mention** | Type `@` and pick it, or write `@agent-code-reviewer` |
| **Whole session** | `claude --agent code-reviewer` replaces the main system prompt with the agent's |
| **Project default** | `"agent": "code-reviewer"` in `.claude/settings.json` |

Use `/tasks` to see running subagents and their transcripts.

## Configuration (frontmatter)

Only `name` and `description` are required. Field names use camelCase, and
unknown fields are silently ignored. The opening `---` must be the first line.

### Identity

| Field | Required | Description |
|---|---|---|
| `name` | ✅ | Unique ID, e.g. `code-reviewer` (no `:`, can't start with `-`) |
| `description` | ✅ | When Claude should delegate here. Keep it short and specific enough to route to exactly one subagent |
| `color` | | Display color: `red`, `blue`, `green`, `yellow`, `purple`, `orange`, `pink`, `cyan` |

### Tools and permissions

| Field | Default | Description |
|---|---|---|
| `tools` | Inherits the main conversation's tools | Allowlist, e.g. `Read, Grep, Glob, Bash` or `mcp__postgres__*` |
| `disallowedTools` | — | Tools to remove, e.g. `Write, Edit` or `mcp__*` |
| `permissionMode` | Inherits | `default`, `acceptEdits`, `auto`, `dontAsk`, `bypassPermissions`, `plan`. Ignored when the main session is in `acceptEdits`, auto or bypass mode |
| `mcpServers` | — | MCP servers for this subagent: an existing server name, or an inline definition |
| `hooks` | — | Hooks that apply only while this subagent runs (same format as settings) |
| `skills` | — | Skills whose full content is loaded into the subagent at startup |

### Model and execution

| Field | Default | Description |
|---|---|---|
| `model` | Main conversation's model | `sonnet`, `opus`, `haiku`, `fable`, a full model ID, or `inherit` |
| `effort` | Session level | `low`, `medium`, `high`, `xhigh`, `max` |
| `maxTurns` | — | Maximum agentic turns; the result is marked partial at the limit |
| `background` | — | `true` always runs it in the background |
| `isolation` | — | `worktree` runs it in a temporary git worktree, so its edits don't touch your checkout |
| `autoCompactWindow` | — | Compact this subagent's context earlier (minimum `100000` tokens) |
| `omitClaudeMd` | `false` | `true` starts it without `CLAUDE.md` files |
| `memory` | — | Persistent memory: `user`, `project` or `local` (see below) |
| `initialPrompt` | — | First message, auto-submitted when run with `--agent` |
| `experimental` | — | Nested options, e.g. `cacheTtl: 1h` |

The model is chosen in this order: the model Claude passes for one call →
the `model` field → `CLAUDE_CODE_SUBAGENT_MODEL` → the main conversation's model.

### Everything at once

```yaml
---
name: migration-helper
description: Drafts new SQL migrations and checks them against the live schema. Use when the schema needs to change.
color: orange
tools: Read, Grep, Glob, Write, mcp__postgres__*
disallowedTools: Bash
permissionMode: acceptEdits
mcpServers:
  - postgres
skills:
  - write-commit-message
hooks:
  PostToolUse:
    - matcher: Write
      hooks:
        - type: command
          command: ./scripts/check-migration.sh
model: sonnet
effort: medium
maxTurns: 20
background: false
isolation: worktree
memory: project
---

System prompt goes here.
```

### Tools in detail

- **Omitting `tools`** inherits the main conversation's tools, except
  interactive ones like `AskUserQuestion` and plan mode. Background
  subagents get a smaller set.
- **`Bash` can write files.** Leaving out Edit and Write doesn't make a
  subagent fully read-only if it has Bash. Narrow it with instructions, a
  `hooks` entry or `permissions.deny` rules.
- **MCP tools:** `mcp__postgres__*` (all tools from one server) in `tools`,
  `mcp__*` in `disallowedTools` to withhold all of them.
- **Subagents can spawn subagents**, up to three levels deep by default.

### Persistent memory

`memory` gives a subagent a folder that survives across sessions:

| Scope | Folder |
|---|---|
| `user` | `~/.claude/agent-memory/<name>/` |
| `project` | `.claude/agent-memory/<name>/` (commit it to share) |
| `local` | `.claude/agent-memory-local/<name>/` |

The first 200 lines of its `MEMORY.md` load into the subagent's prompt.
**Watch out:** enabling memory adds Read, Write and Edit to the subagent, and
they work outside the memory folder too. That's why the read-only
`code-reviewer` in this repo doesn't use memory.

## Built-in subagents

Claude Code ships with several, which you can override with a file of the
same `name`:

| Subagent | Purpose |
|---|---|
| `Explore` | Fast, read-only codebase search |
| `Plan` | Research during plan mode (read-only) |
| `general-purpose` | Multi-step tasks that both explore and change things |
| `claude-code-guide`, `statusline-setup`, `web-fetch` | Specialized helpers |

## Examples in this repo

### [`code-reviewer`](../.claude/agents/code-reviewer.md)

| Setting | Why |
|---|---|
| `tools: Read, Grep, Glob, Bash` | No Edit/Write. Bash only for `git diff`, `make lint`, `make test` (stated in its prompt) |
| `model: opus`, `effort: high` | A review is worth a strong model thinking carefully |
| "Use proactively … before committing" | Claude runs it on its own after making changes |
| System prompt | A checklist made of *this* project's risks: Go/TS contract drift, a `Store` method missing from `MemoryStore`, edited migrations |

Try it: make a change, then ask *"review my changes"* or type `@agent-code-reviewer`.

### [`db-analyst`](../.claude/agents/db-analyst.md)

| Setting | Why |
|---|---|
| `tools: mcp__postgres__*, Read, Grep, Glob` | Its only access to the database is the read-only MCP server from `.mcp.json`; no Bash |
| `model: sonnet` | Enough for SQL, cheaper than the main session |
| `maxTurns: 15` | Keeps a data question from turning into a long exploration |
| System prompt | Check the real schema first, always `LIMIT`, report drift between the database and the migrations |

Try it (with `make db-up` running): *"how many tasks are done, and is there an
index that would help listing them by status?"*

## Best practices

- **One job per subagent**, with a description that routes to it and nothing else.
- **Give it the fewest tools that work.** Read-only for reviewers and analysts.
- **Write the system prompt for the project**, not generically: name the
  files, rules and risks that matter here.
- **Define the output format.** The main conversation only sees the final
  answer, so make it short and structured.
- **Pick the model per job:** `haiku`/`sonnet` for lookups and summaries,
  `opus` for reviews and hard reasoning.
- **Commit project subagents** so the whole team uses the same specialists.

Official docs: https://code.claude.com/docs/en/sub-agents
