# TODO

Customizations Claude Code supports that this guide doesn't cover yet.
We'll work through them one by one.

**Already covered:** `CLAUDE.md`, `.claude/rules/`, `.claude/skills/`,
`.claude/settings.json`, `.claude/settings.local.json`, `.claude/hooks/`.

> Items marked **(verify)** were listed from memory, not from the docs.
> Check them against https://code.claude.com/docs before writing them up.

## 1. Project-level files and folders

### Priority

- [x] **`.mcp.json`** (repo root)
  Defines MCP servers for the project (a database, GitHub, a browser, …).
  It's committed, so the whole team shares the servers, and each person
  approves them the first time.
  - Add a `postgres` server: `settings.json` already enables it with
    `"enabledMcpjsonServers": ["postgres"]`, but no `.mcp.json` exists yet.
    It should point at the Docker Postgres on port 5433 (`acme_tasks` database).
  - Add `mcp.README.md`.

- [x] **`.claude/agents/*.md`**
  Custom subagents: specialists with their own system prompt, tool list and
  model (for example a code reviewer or a test writer). Markdown with
  frontmatter (`name`, `description`, `tools`, `model`, …), similar to skills.
  - Add two example agents.
  - Add `agents.README.md` with every frontmatter field.

- [ ] **`CLAUDE.local.md`**
  Personal project instructions, git-ignored. The file exists but is empty.
  - Fill it with realistic personal notes (local URLs, preferences).

- [ ] **Nested `CLAUDE.md`** (e.g. `frontend/CLAUDE.md`)
  Instructions for one part of the codebase, loaded when Claude works with
  files in that folder.
  - Add one small example, e.g. `frontend/CLAUDE.md` with Vite/React notes that only matter there.

### Mention in the README

- [ ] **`.claude/CLAUDE.md`**: an alternative location for the project
  `CLAUDE.md`.
- [ ] **`.claude/commands/*.md`**: the older form of slash commands. Still
  works, replaced by skills (already mentioned in `skills.README.md`).

### Optional

- [ ] **`.claude/output-styles/*.md`** **(verify)**
  Custom output styles that change how Claude responds (for example more
  explanation, or a teaching mode). Picked with `/output-style` or the
  `outputStyle` setting.
- [ ] **`.claude/workflows/`**
  Saved multi-agent workflow scripts you can run by name. Advanced.
- [ ] **`.worktreeinclude`** **(verify)**
  Lists git-ignored files (like `.env`) to copy into new git worktrees. Niche.

## 2. User-level and machine-level files (outside the repo)

Document these in the README, since they can't be shown as files in the repo.

- [ ] **`~/.claude/CLAUDE.md`, `~/.claude/rules/`, `~/.claude/skills/`,
  `~/.claude/agents/`**: personal versions of the above, for every project.
- [ ] **`~/.claude/settings.json`**: your settings for every project.
- [ ] **`~/.claude/keybindings.json`**: custom keyboard shortcuts.
- [ ] **`~/.claude.json`**: app state and user-scoped MCP servers. Managed by
  Claude Code; don't edit it by hand.
- [ ] **`/etc/claude-code/managed-settings.json`** (Linux) **(verify path)**:
  admin-enforced settings and a managed `CLAUDE.md` that can't be overridden.

## 3. Files Claude Code respects but doesn't own

- [ ] **`.gitignore`**: respected for `@` file suggestions and file search
  (the `respectGitignore` setting).
- [ ] **`AGENTS.md`** **(verify)**: used by other coding agents. Not read
  automatically, as far as we know; the usual approach is to add
  `@AGENTS.md` inside `CLAUDE.md`.
- [ ] **Plugins**: enabled with `enabledPlugins` in settings. They bundle
  skills, agents, hooks and MCP servers into one installable package; their
  contents live in a plugin cache, not in your repo.

## 4. Other open items

- [ ] Add a note to the hooks section of `settings.README.md`: hooks that use
  `$CLAUDE_PROJECT_DIR` break if Claude Code is started in another folder and
  then moved into the repo with `/cd`, because the variable keeps the folder
  the session started in.
- [ ] Decide whether `CLAUDE.md` should keep `See @README.md`. It shows how
  imports work, but adds the whole README to Claude's context every session.
