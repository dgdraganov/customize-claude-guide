# Skills — `.claude/skills/`

## What are skills?

A skill is a folder containing a `SKILL.md` file — instructions for a
specific task or workflow, plus optional supporting files (templates, scripts,
reference docs). Every skill is also a slash command: `/skill-name`.

Skills use **progressive disclosure**: at session start Claude only sees each
skill's `name` and `description`. The full body is loaded only when the skill
is invoked, and bundled files are read only when the instructions need them.
That means you can have many skills without paying a context cost for each.

```
.claude/skills/
└── new-api-endpoint/
    ├── SKILL.md        # required: frontmatter + instructions
    ├── handler_template.go  # optional: referenced from SKILL.md
    └── scripts/
        └── check.sh    # optional: run via ${CLAUDE_SKILL_DIR}/scripts/check.sh
```

## How skills are invoked

| Mode | How | Configure with |
|---|---|---|
| **By Claude (automatic)** | Claude matches your request against the `description` and loads the skill | default behavior |
| **By you (manual)** | Type `/skill-name [arguments]` | default behavior |
| **Manual only** | Claude never triggers it on its own | `disable-model-invocation: true` |
| **Claude only** | Hidden from the `/` menu — background knowledge | `user-invocable: false` |
| **By file** | Activates when Claude works with matching files | `paths:` |

## When to use skills

Use a skill for **procedures** — things Claude should *do* in a repeatable way,
or specialized knowledge that's only needed sometimes.

- ✅ Repeatable workflows: scaffolding, releases, deploys, migrations, PR reviews
- ✅ Tasks with a precise output format (commit messages, changelogs, reports)
- ✅ Domain knowledge needed only occasionally (an internal API, a file format)
- ✅ Bundling scripts/templates with the instructions that use them
- ❌ Standing conventions that always apply → use **rules** or `CLAUDE.md`
- ❌ Hard enforcement → use **settings / hooks**

**Rule of thumb:** if you find yourself pasting the same multi-step prompt
into Claude repeatedly, turn it into a skill.

## Where skills live

| Location | Scope |
|---|---|
| `.claude/skills/<name>/SKILL.md` | This project — commit it to share with the team |
| `~/.claude/skills/<name>/SKILL.md` | All your projects (personal) |
| Plugins | Installed via plugins, namespaced as `/plugin-name:skill-name` |
| Managed (enterprise) settings | Organization-wide |

Legacy `.claude/commands/*.md` files still work as slash commands and support
the same frontmatter except `name` and `paths`. Skills are the recommended
format going forward.

## Configuration (frontmatter)

All fields are optional; `description` is strongly recommended. Field names
must match exactly — **unrecognized fields are silently ignored**.

### Identity & discovery

| Field | Default | Description |
|---|---|---|
| `name` | Directory name | Slash command name shown in the `/` menu |
| `description` | First non-empty line of the body | What the skill does **and when to use it**. Claude uses this to decide when to apply the skill |
| `when_to_use` | — | Extra trigger context, appended to `description` (combined limit: 1,536 characters in the skill listing) |

### Invocation

| Field | Default | Description |
|---|---|---|
| `disable-model-invocation` | `false` | `true` = only you can run it via `/name`. Also blocks preloading into subagents |
| `user-invocable` | `true` | `false` = hidden from the `/` menu; only Claude can use it |
| `paths` | — | Glob patterns (same format as rules) for files that activate the skill |

### Arguments

| Field | Default | Description |
|---|---|---|
| `argument-hint` | — | Hint shown in `/` autocomplete, e.g. `<service> [env]` |
| `arguments` | — | Named positional arguments (YAML list or space-separated string) → usable as `$name` |

### Tools & permissions

| Field | Default | Description |
|---|---|---|
| `allowed-tools` | — | Tools Claude may use without a permission prompt while the skill is active, e.g. `Bash(git diff:*) Read` |
| `disallowed-tools` | — | Tools removed from Claude's toolset while the skill is active |

### Execution

| Field | Default | Description |
|---|---|---|
| `model` | session model | Model to use for this skill, or `inherit` |
| `effort` | session effort | `low` \| `medium` \| `high` \| `xhigh` \| `max` |
| `context` | — | `fork` = run the skill in an isolated subagent context |
| `agent` | `general-purpose` | Subagent type to use with `context: fork` |
| `background` | `true` | With `context: fork`: `false` waits for the subagent's result |
| `shell` | `bash` | `bash` or `powershell` — shell used for `` !`command` `` injection |
| `hooks` | — | Hooks scoped to this skill, keyed by event (e.g. `PreToolUse`) |

### Informational (accepted, not acted on by Claude Code)

| Field | Description |
|---|---|
| `license` | License of the skill |
| `compatibility` | Environment requirements (max 500 chars) |
| `metadata` | Free-form key/value map (owner, version, …) |

> **Portability:** outside Claude Code (claude.ai uploads, the Skills API) only
> `name`, `description`, `allowed-tools`, `license`, `compatibility` and
> `metadata` are accepted — any other field is an error there.

### Everything at once

```yaml
---
# --- Identity & discovery ---
name: deploy-service
description: Deploys a service to staging or production. Use when the user asks to deploy or release.
when_to_use: After tests pass on main, or when asked to ship a hotfix.

# --- Invocation ---
disable-model-invocation: true
user-invocable: true
paths:
  - "deploy/**/*.yaml"

# --- Arguments ---
argument-hint: <service> [env]
arguments: [service, env]

# --- Tools & permissions ---
allowed-tools: Bash(kubectl:*) Bash(git:*) Read
disallowed-tools: Write Edit

# --- Execution ---
model: claude-sonnet-5-5
effort: high
context: fork
agent: general-purpose
background: false
shell: bash
hooks:
  PreToolUse:
    - matcher: Bash
      hooks:
        - type: command
          command: ./scripts/check-deploy-window.sh

# --- Informational ---
license: MIT
compatibility: Requires kubectl and cluster access
metadata:
  owner: platform-team
  version: 1.2.0
---
```

## Body syntax

### String substitutions

| Syntax | Replaced with |
|---|---|
| `$ARGUMENTS` | Everything typed after the command (appended as `ARGUMENTS: …` if no placeholder is used) |
| `$ARGUMENTS[0]`, `$0`, `$1`, … | A positional argument (0-based; shell-style quoting: `"hello world"` is one argument) |
| `$service` | A named argument declared in `arguments:` |
| `${CLAUDE_SKILL_DIR}` | The skill's own directory — use it to reference bundled scripts |
| `${CLAUDE_PROJECT_DIR}` | The project root |
| `${CLAUDE_SESSION_ID}` | The current session ID |
| `${CLAUDE_EFFORT}` | The current effort level |
| `${CLAUDE_PLUGIN_ROOT}`, `${CLAUDE_PLUGIN_DATA}` | Plugin install / data directory (plugin skills only) |

Escape a literal dollar sign with a backslash: `\$1.00`.

### Dynamic context injection

Run a shell command **before** Claude sees the skill; its output replaces the line:

```markdown
Current changes:
!`git diff HEAD`
```

For multi-line scripts, open a fenced code block with ` ```! `. A non-zero
exit code aborts the skill invocation. Admins can disable this feature with
`"disableSkillShellExecution": true` in settings.

## Best practices

- **Write the description for Claude, not humans:** state *what* it does and
  *when* to use it, including trigger phrases ("Use when the user asks to…").
- **Use `disable-model-invocation: true`** for anything with side effects
  (deploys, releases, sending messages) so it only runs when you ask.
- **Keep `SKILL.md` focused**; move long reference material into bundled
  files and link to them — they're read only when needed.
- **Grant the minimum `allowed-tools`** — scope Bash permissions to specific
  commands (`Bash(git diff:*)`), not `Bash`.
- **Use `context: fork`** for heavy, self-contained tasks so their exploration
  doesn't fill your main conversation.
- **Double-check field names** — a typo is silently ignored.

## Examples in this repo

- [`.claude/skills/write-commit-message/`](../.claude/skills/write-commit-message/SKILL.md) — invoked by Claude automatically, with `allowed-tools`
- [`.claude/skills/new-api-endpoint/`](../.claude/skills/new-api-endpoint/SKILL.md) — manual only, with arguments and a bundled Go template.
  Adds an endpoint end to end: store method, handler, route, Go tests and the
  frontend client function. Try `/new-api-endpoint GET /api/tasks/{id}`.

Official docs: https://code.claude.com/docs/en/skills
