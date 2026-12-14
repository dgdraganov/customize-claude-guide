# Settings — `.claude/settings.json` & `.claude/settings.local.json`

## What are settings?

Settings files are JSON files that configure **how Claude Code behaves**:
what Claude may do without asking, which environment variables it gets,
which scripts run automatically (hooks), which model it uses, and more.

They're different from `CLAUDE.md` and rules:

| | `CLAUDE.md` / rules | Settings |
|---|---|---|
| Format | Markdown | JSON |
| What it is | Instructions Claude *reads* | Configuration Claude Code *enforces* |
| Example | "Never edit lockfiles by hand" | `"deny": ["Edit(./backend/go.sum)"]` (actually blocked) |

**Rule of thumb:** if it must *always* happen or *never* happen, put it in
settings. If it's guidance, put it in `CLAUDE.md` or a rule.

## The two project files

| | `.claude/settings.json` | `.claude/settings.local.json` |
|---|---|---|
| Purpose | Team-wide settings | Your personal settings for this project |
| Committed to git? | ✅ Yes | ❌ No (git-ignored) |
| Typical content | Shared permissions, security denies, team hooks, MCP servers | Your preferred model, extra permissions, local paths, personal notifications |
| Priority | Lower | Higher — overrides `settings.json` |

> In this example repo, `settings.local.json` is force-added to git
> (`git add -f`) so you can see it. In a real project, keep it out of git.
> Claude Code can add it to your global git excludes automatically.

### All settings locations, highest priority first

| Priority | Scope | File |
|---|---|---|
| 1 | Managed (organization) | `managed-settings.json`, MDM policy, or server-managed settings |
| 2 | Command line | `claude --settings <file-or-json>` (one session only) |
| 3 | Project local | `.claude/settings.local.json` |
| 4 | Shared project | `.claude/settings.json` |
| 5 | User | `~/.claude/settings.json` (all your projects) |

- A higher level overrides the **same key** from a lower level.
- **Lists merge** across levels: `permissions.allow` from your user settings,
  the project file and your local file all apply together.
- Managed settings can't be overridden, and some keys are only valid there.
- Some keys are ignored in a committed repository file and only work in
  user or managed settings (for example `defaultMode: "auto"` or
  `"bypassPermissions"`).
- In a committed file, `permissions.allow`, `additionalDirectories`, hooks
  and most `env` values only take effect after you accept the
  workspace-trust dialog for the folder.

---

## `.claude/settings.json` in this repo, explained

```jsonc
{
  // Gives your editor autocomplete and validation for every key.
  "$schema": "https://json.schemastore.org/claude-code-settings.json",

  "permissions": {
    // Runs without asking: tests, linters, builds and read-only git.
    "allow": [
      "Bash(make test)",                 // this exact command
      "Bash(make test-backend)",
      "Bash(make test-frontend)",
      "Bash(make lint)",
      "Bash(make fmt)",
      "Bash(go test *)",                 // any command starting with "go test"
      "Bash(go vet *)",
      "Bash(go build *)",
      "Bash(npm test)",
      "Bash(npm run lint)",
      "Bash(npm run build)",
      "Bash(npx vitest run *)",
      "Bash(git status)",
      "Bash(git diff *)",
      "Bash(git log *)",
      "WebFetch(domain:pkg.go.dev)",     // fetch docs from these sites
      "WebFetch(domain:react.dev)",
      "WebFetch(domain:vite.dev)",
      "mcp__postgres__list_schemas",     // read-only MCP tools from .mcp.json;
      "mcp__postgres__list_objects",     // execute_sql still prompts
      "mcp__postgres__get_object_details",
      "mcp__postgres__explain_query"
    ],
    // Always asks first, even if another rule would allow it.
    "ask": [
      "Bash(git push *)",
      "Bash(go get *)",                  // adds a Go dependency
      "Bash(npm install *)",             // adds an npm dependency
      "Bash(make migrate)"               // changes the database schema
    ],
    // Always blocked.
    "deny": [
      "Read(./.env)",                    // holds DATABASE_URL; keep it out of Claude's context
      "Edit(./backend/go.sum)",          // lockfiles change only through go mod / npm
      "Edit(./frontend/package-lock.json)",
      "Bash(rm -rf *)"
    ],
    // Permission mode a session starts in (see "Permission modes" below).
    "defaultMode": "default"
  },

  // Environment variables set for every Claude Code session in this project.
  "env": {
    "GOTOOLCHAIN": "local",              // never auto-download a different Go version
    "DISABLE_TELEMETRY": "1"
  },

  // Scripts that run automatically. They live in .claude/hooks/ and receive
  // the event as JSON on stdin.
  "hooks": {
    // At startup or resume: print the git branch, recent commits and whether
    // Postgres is running. On SessionStart, a hook's output is added to
    // Claude's context.
    "SessionStart": [
      {
        "matcher": "startup|resume",
        "hooks": [
          { "type": "command", "command": "\"$CLAUDE_PROJECT_DIR\"/.claude/hooks/session-context.sh" }
        ]
      }
    ],
    // Before any shell command: block destructive ones (rm -rf, force push,
    // DROP TABLE, docker compose down -v). Exit code 2 blocks the call and
    // tells Claude why.
    "PreToolUse": [
      {
        "matcher": "Bash",
        "hooks": [
          { "type": "command", "command": "\"$CLAUDE_PROJECT_DIR\"/.claude/hooks/block-dangerous-bash.sh" }
        ]
      }
    ],
    // After Claude edits or writes a file: gofmt for Go, Prettier for frontend files.
    "PostToolUse": [
      {
        "matcher": "Edit|Write",
        "hooks": [
          { "type": "command", "command": "\"$CLAUDE_PROJECT_DIR\"/.claude/hooks/format-file.sh" }
        ]
      }
    ]
  },

  // Turns on the "postgres" server defined in the project's .mcp.json.
  "enabledMcpjsonServers": ["postgres"],

  // Commits get no "Co-Authored-By: Claude ..." trailer. An empty string
  // hides it; any other text replaces it. "pr" does the same for PR footers.
  "attribution": { "commit": "" },

  // Delete local chat transcripts older than 30 days.
  "cleanupPeriodDays": 30
}
```

> **Syntax note:** `Bash(git diff *)` (a space, then `*`) means "commands
> starting with `git diff`". Older configs write this as `Bash(git diff:*)`,
> which still works but is the legacy form.

> **Lesson learned while building this repo:** an earlier version denied
> `Read(./.env.*)` to cover files like `.env.production`. It also matched
> `.env.example`, so Claude couldn't create or read the safe example file.
> Deny rules apply to writes as well as reads, so keep them as narrow as the
> secret they protect.

## `.claude/settings.local.json` in this repo, explained

```jsonc
{
  "$schema": "https://json.schemastore.org/claude-code-settings.json",

  "permissions": {
    // Merged with the allow list from settings.json, not replacing it.
    "allow": [
      "Bash(docker compose *)",   // I'm fine with Claude managing my local Postgres
      "Bash(make db-up)",
      "Bash(make dev)",
      "Edit(./backend/**)",       // edit source files without asking
      "Edit(./frontend/src/**)"
    ],
    // Overrides "default" from settings.json: apply file edits without asking.
    "defaultMode": "acceptEdits"
  },

  // A machine-specific value that doesn't belong in a shared file.
  "env": {
    "DATABASE_URL": "postgres://acme:acme@localhost:5433/acme_tasks?sslmode=disable"
  },

  // Personal preferences.
  "model": "opus",                  // or an exact model ID like "claude-sonnet-5-5"
  "effortLevel": "high",            // low | medium | high | xhigh | max
  "alwaysThinkingEnabled": true,
  "spinnerTipsEnabled": false,

  // Custom status line: any command; its first line of output is shown.
  "statusLine": {
    "type": "command",
    "command": "echo \"$(basename \"$PWD\") on $(git branch --show-current 2>/dev/null)\""
  },

  // Desktop notifications, merged with the hooks from settings.json.
  "hooks": {
    "Notification": [
      {
        "matcher": "permission_prompt",   // Claude needs a permission decision
        "hooks": [{ "type": "command", "command": "command -v notify-send >/dev/null && notify-send 'Claude Code' 'Claude needs your permission'" }]
      },
      {
        "matcher": "idle_prompt",         // Claude is waiting for your input
        "hooks": [{ "type": "command", "command": "command -v notify-send >/dev/null && notify-send 'Claude Code' 'Claude is waiting for your input'" }]
      }
    ]
  }
}
```

### What goes where?

| Put it in `settings.json` (shared) | Put it in `settings.local.json` (personal) |
|---|---|
| Security denies (`.env`, secrets) | Your preferred `model`, `effortLevel` |
| Permissions everyone needs (lint, test) | Extra permissions for your own workflow |
| Team hooks (formatting, safety checks) | Notifications, status line |
| Shared MCP servers | Local paths, local database URLs |
| Project `env` values | `defaultMode` to suit how you work |

---

## Permissions

### Rule syntax

| Rule | Matches |
|---|---|
| `Bash` | Every shell command |
| `Bash(npm run lint)` | Exactly this command |
| `Bash(npm run test *)` | Commands starting with `npm run test` |
| `Read(./.env)` | Reading `.env` in the project root |
| `Read(./secrets/**)` | Reading anything under `secrets/` |
| `Read(~/.zshrc)` | A file in your home directory |
| `Edit(./src/**)` | Editing/writing files under `src/` |
| `WebFetch(domain:example.com)` | Fetching pages from example.com |
| `mcp__postgres__query` | One tool from an MCP server |
| `mcp__github__get_*` | Several tools from an MCP server |
| `mcp__*` | All MCP tools |

Order of evaluation: **`deny` → `ask` → `allow`**; the first match wins. So a
`deny` can never be undone by an `allow`, at any level.

### Other `permissions` keys

| Key | Example | What it does |
|---|---|---|
| `additionalDirectories` | `["../docs"]` | Folders outside the project Claude may access |
| `defaultMode` | `"acceptEdits"` | Starting permission mode |
| `disableBypassPermissionsMode` | `"disable"` | Nobody can turn permission checks off |
| `blockReadsOutsideWorkingDirectories` | `true` | File tools refuse reads outside the project |
| `blockWritesOutsideWorkingDirectories` | `true` | File tools refuse writes outside the project |
| `denyInsteadOfPrompting` | `true` | Anything that would prompt is denied instead |

### Permission modes (`defaultMode`)

| Mode | Behavior |
|---|---|
| `default` | Asks the first time each tool is used |
| `acceptEdits` | Applies file edits without asking |
| `plan` | Read-only: Claude plans but can't change anything |
| `auto` | A classifier approves safe actions (user/managed settings only) |
| `dontAsk` | Denies anything not pre-approved instead of asking |
| `bypassPermissions` | Skips all checks — only for isolated sandboxes (user/managed settings only) |

---

## Hooks

Hooks run your own scripts (or prompts, HTTP calls, MCP tools) automatically
at specific moments. Unlike instructions, they **always** run.

### Structure

```jsonc
"hooks": {
  "<EventName>": [               // when
    {
      "matcher": "Edit|Write",   // filter (tool name, source, ...); omit = everything
      "hooks": [                 // what to run
        { "type": "command", "command": "./script.sh", "timeout": 60 }
      ]
    }
  ]
}
```

The hook gets a JSON description of the event on **stdin**. Its **exit code**
decides what happens:

| Exit code | Meaning |
|---|---|
| `0` | Success. On some events (`SessionStart`, `UserPromptSubmit`) stdout is added to Claude's context |
| `2` | Block. On events that can block, the action is stopped and stderr is the reason |
| other | Non-blocking error; the action continues |

Instead of exit codes, a hook can print JSON for finer control, such as
`{"hookSpecificOutput": {"hookEventName": "PreToolUse", "permissionDecision": "deny", "permissionDecisionReason": "..."}}`.

The variable `$CLAUDE_PROJECT_DIR` points to the project root; use it for
script paths: `"\"$CLAUDE_PROJECT_DIR\"/.claude/hooks/check.sh"`.

### Hook types

| Type | What runs | Key fields |
|---|---|---|
| `command` | A shell command or script | `command`, `args`, `async`, `shell`, `timeout` |
| `http` | A POST request with the event JSON | `url`, `headers`, `allowedEnvVars` |
| `mcp_tool` | A tool on a configured MCP server | `server`, `tool`, `input` |
| `prompt` | A one-shot model check that answers `ok: true/false` | `prompt` (`$ARGUMENTS` = event JSON), `model` |
| `agent` | A subagent that can use tools to verify something (experimental) | `prompt`, `model`, `timeout` |

All types also accept `if` (a permission rule like `"Bash(git push *)"`, for
tool events), `timeout` and `statusMessage`.

```jsonc
{ "type": "command", "command": "\"$CLAUDE_PROJECT_DIR\"/.claude/hooks/lint.sh" }
{ "type": "http", "url": "https://hooks.example.com/claude", "headers": { "Authorization": "Bearer $TOKEN" }, "allowedEnvVars": ["TOKEN"] }
{ "type": "mcp_tool", "server": "security-scanner", "tool": "scan_file", "input": { "file_path": "${tool_input.file_path}" } }
{ "type": "prompt", "if": "Bash(git push *)", "prompt": "Answer ok: false if this pushes to main: $ARGUMENTS" }
{ "type": "agent", "prompt": "Run the tests and answer ok: false if any fail. $ARGUMENTS", "timeout": 120 }
```

### Hook events

| Event | Fires when | Matcher filters on |
|---|---|---|
| **Session** | | |
| `SessionStart` | A session starts or resumes | `startup`, `resume`, `clear`, `compact`, `fork` |
| `Setup` | `claude --init-only`, or `--init` / `--maintenance` with `-p` | `init`, `maintenance` |
| `SessionEnd` | A session ends | `clear`, `resume`, `logout`, `prompt_input_exit`, `other` |
| **Prompts & responses** | | |
| `UserPromptSubmit` | You submit a prompt, before Claude sees it | — |
| `UserPromptExpansion` | A slash command expands into a prompt | command name |
| `MessageDisplay` | Claude's reply text is displayed | — |
| `Stop` | Claude finishes responding | — |
| `StopFailure` | A turn ends because of an API error | `rate_limit`, `server_error`, … |
| **Tools & permissions** | | |
| `PreToolUse` | Before a tool runs (can block) | tool name |
| `PostToolUse` | After a tool succeeds | tool name |
| `PostToolUseFailure` | After a tool fails | tool name |
| `PostToolBatch` | After a batch of parallel tool calls | — |
| `PermissionRequest` | A permission dialog is about to appear | tool name |
| `PermissionDenied` | Auto mode denies a tool call | tool name |
| `PreSkillShellCommand` | Before a skill's `` !`command` `` runs | `Bash`, `PowerShell` |
| **Subagents & tasks** | | |
| `SubagentStart` / `SubagentStop` | A subagent starts / finishes | agent type |
| `TaskCreated` / `TaskCompleted` | A task is created / marked complete | — |
| `TeammateIdle` | An agent-team teammate is about to go idle | — |
| **Context & config** | | |
| `InstructionsLoaded` | `CLAUDE.md` or a rule is loaded | `session_start`, `path_glob_match`, … |
| `PreCompact` / `PostCompact` | Before / after context compaction | `manual`, `auto` |
| `ConfigChange` | A settings file changes mid-session | `user_settings`, `project_settings`, … |
| `PreModelSwitch` / `PostModelSwitch` | Before / after the model changes | model name |
| **Files & directories** | | |
| `CwdChanged` | The working directory changes | — |
| `DirectoryAdded` | A directory is added with `/add-dir` | `slash_command`, `register_repo_root` |
| `FileChanged` | A watched file changes on disk | file names, e.g. `.env\|.envrc` |
| `WorktreeCreate` / `WorktreeRemove` | A git worktree is created / removed (replaces the default logic) | — |
| **Notifications & MCP** | | |
| `Notification` | Claude Code sends a notification | `permission_prompt`, `idle_prompt`, … |
| `Elicitation` / `ElicitationResult` | An MCP server asks you for input / you answer | MCP server name |

Use `/hooks` inside Claude Code to see the active hooks, and
`"disableAllHooks": true` to turn them all off.

---

## Other commonly used settings

| Key | Example | What it does |
|---|---|---|
| **Model** | | |
| `model` | `"opus"` | Default model |
| `effortLevel` | `"high"` | Default reasoning effort |
| `availableModels` | `["sonnet", "haiku"]` | Limit which models can be picked |
| `alwaysThinkingEnabled` | `true` | Extended thinking on by default |
| `outputStyle` | `"Explanatory"` | Response style |
| `language` | `"japanese"` | Language Claude replies in |
| **Git** | | |
| `attribution` | `{"commit": "...", "pr": "...", "sessionUrl": false}` | Co-author line on commits, footer on PRs (`""` hides one) |
| `includeGitInstructions` | `false` | Leave out the built-in commit/PR instructions |
| **Sandbox** | | |
| `sandbox.enabled` | `true` | Run shell commands in an isolated sandbox |
| `sandbox.excludedCommands` | `["docker *"]` | Commands that run outside it |
| `sandbox.filesystem.denyRead` | `["~/.ssh"]` | Paths sandboxed commands can't read |
| `sandbox.network.allowedDomains` | `["registry.npmjs.org"]` | Only these hosts are reachable |
| **MCP servers** | | |
| `enableAllProjectMcpServers` | `true` | Approve every server in `.mcp.json` |
| `enabledMcpjsonServers` / `disabledMcpjsonServers` | `["postgres"]` | Approve / reject specific ones |
| **Plugins** | | |
| `enabledPlugins` | `{"formatter@acme": true}` | Plugins on for this project |
| `extraKnownMarketplaces` | `{"acme": {"source": {"source": "github", "repo": "acme/plugins"}}}` | Suggest a plugin marketplace to the team |
| **Context & memory** | | |
| `autoCompactEnabled` | `false` | Turn off automatic compaction |
| `claudeMdExcludes` | `["vendor/**/CLAUDE.md"]` | Ignore some CLAUDE.md files |
| `plansDirectory` | `"./docs/plans"` | Where plan files are saved |
| `respectGitignore` | `true` | `@` file suggestions skip git-ignored files |
| **Interface** | | |
| `statusLine` | `{"type": "command", "command": "..."}` | Custom status line |
| `companyAnnouncements` | `["Run tests before PRs"]` | Messages shown at startup |
| `spinnerTipsEnabled` | `false` | Hide tips while Claude works |
| `theme` | `"dark"` | Color theme |
| **Housekeeping** | | |
| `cleanupPeriodDays` | `30` | How long local transcripts are kept |
| `autoUpdatesChannel` | `"stable"` | Update channel |
| `apiKeyHelper` | `"./scripts/get-key.sh"` | Script that prints an API key |

This is a selection. The full reference lists 150+ keys, including about 40
that only organization admins can set in managed settings.

## Best practices

- **Add `$schema`** to every settings file for autocomplete and typo checks.
- **Deny secrets** (`.env`, keys, credentials) in the shared file, so the
  protection applies to everyone.
- **Allow narrowly:** `Bash(npm run lint)` rather than `Bash(npm *)`.
- **Keep personal things local:** model, notifications, local paths.
- **Keep hook scripts in `.claude/hooks/`** and reference them with
  `$CLAUDE_PROJECT_DIR`, so they work from any subfolder.
- **Make hooks fast and quiet:** they run on every matching event.
- **Use `/permissions` and `/hooks`** to inspect what's active, and `/config`
  for simple preferences.

Official docs:
- Settings: https://code.claude.com/docs/en/settings
- Permissions: https://code.claude.com/docs/en/permissions
- Hooks: https://code.claude.com/docs/en/hooks
