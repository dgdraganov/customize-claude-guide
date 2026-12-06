# customize-claude-guide

An example project that shows **how to customize Claude Code's behavior inside a
repository**. Every file Claude Code reads from a project is here, filled
with realistic examples and comments explaining what each one does.

Clone it, look around, and copy the pieces you need into your own projects.

> **About the example project:** the files describe a made-up TypeScript /
> Express / PostgreSQL app called "Acme Tasks API". There's no application
> code. The app only exists to make the examples concrete.

## What's in here

```
.
├── CLAUDE.md                     # Project instructions, loaded every session
├── CLAUDE.local.md               # Your personal project instructions (git-ignored)
├── .claude/
│   ├── settings.json             # Team settings: permissions, env, hooks
│   ├── settings.local.json       # Your personal settings (git-ignored)
│   ├── rules/                    # Topic-based instructions
│   │   ├── code-style.md         #   always loaded
│   │   └── testing.md            #   loaded only when test files are touched
│   ├── skills/                   # Reusable workflows, also /slash-commands
│   │   ├── write-commit-message/ #   Claude can use it on its own
│   │   └── new-api-endpoint/     #   runs only when you type the command
│   └── hooks/                    # Scripts that settings.json runs automatically
│       ├── session-context.sh
│       ├── block-dangerous-bash.sh
│       └── format-file.sh
├── rules.README.md               # Guide: rules
├── skills.README.md              # Guide: skills
└── settings.README.md            # Guide: settings, permissions and hooks
```

## The building blocks

| File / folder | What it's for | Loaded | Shared with the team? |
|---|---|---|---|
| `CLAUDE.md` | Project overview, key commands, things Claude can't guess | Every session | ✅ Committed |
| `CLAUDE.local.md` | Personal notes for this project (your sandbox URLs, preferences) | Every session | ❌ Git-ignored |
| `.claude/rules/` | Focused standing instructions, optionally scoped to file paths | Every session, or when matching files are used | ✅ Committed |
| `.claude/skills/` | Step-by-step workflows Claude runs on demand | When invoked, by you or by Claude | ✅ Committed |
| `.claude/settings.json` | Enforced configuration: permissions, env, hooks, MCP servers | Every session | ✅ Committed |
| `.claude/settings.local.json` | Personal overrides: model, extra permissions, notifications | Every session | ❌ Git-ignored |
| `.claude/hooks/` | Scripts that hooks in the settings files run | When their hook event fires | ✅ Committed |

### Instructions vs. configuration

There are two kinds of customization:

- **Instructions** (`CLAUDE.md`, `CLAUDE.local.md`, rules, skills) are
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
| Keep coding conventions organized by topic | A rule in `.claude/rules/` |
| Apply conventions only to some files (tests, API, frontend) | A rule with `paths:` |
| Package a repeatable workflow or a `/command` | A skill in `.claude/skills/` |
| Let Claude run safe commands without asking | `permissions.allow` in settings |
| Block access to secrets or dangerous commands | `permissions.deny` in settings |
| Run a script automatically (format, check, notify) | A hook in settings |
| Change my model, notifications or status line | `.claude/settings.local.json` |

### Shared vs. personal

Each kind has a team version and a personal version:

| | Team (committed) | Personal (git-ignored) | All your projects |
|---|---|---|---|
| Instructions | `CLAUDE.md` | `CLAUDE.local.md` | `~/.claude/CLAUDE.md` |
| Settings | `.claude/settings.json` | `.claude/settings.local.json` | `~/.claude/settings.json` |
| Rules | `.claude/rules/` | — | `~/.claude/rules/` |
| Skills | `.claude/skills/` | — | `~/.claude/skills/` |

The two `.local` files are listed in [`.gitignore`](.gitignore). In this repo
they're force-added (`git add -f`) so you can see them. In a real project,
keep them out of git.

## Guides

Each building block has a detailed guide with every config field:

- **[rules.README.md](rules.README.md)**: always-on vs. path-scoped rules,
  glob patterns, where rules live.
- **[skills.README.md](skills.README.md)**: how skills are triggered, every
  frontmatter field, `$ARGUMENTS` and other substitutions.
- **[settings.README.md](settings.README.md)**: both settings files
  explained line by line, permission rules, all hook types and events, and
  other common settings.

## Try it

Open the project in Claude Code and watch the customizations work:

```bash
cd customize-claude-guide
claude
```

1. **Hooks:** at startup, `session-context.sh` gives Claude the current
   branch and recent commits. Ask *"what branch am I on?"*.
2. **Skills:** type `/` to see `/write-commit-message` and
   `/new-api-endpoint` in the menu.
3. **Permissions:** ask Claude to read `.env`. The `deny` rule blocks it.
4. **Rules:** ask Claude to write a test in `src/` and it follows
   `testing.md`, which loads only for test files.
5. **Inspect:** run `/memory` to see the loaded instruction files,
   `/permissions` for the active rules and `/hooks` for the configured hooks.

Claude Code asks you to trust the folder the first time. Hooks and `allow`
rules from committed files only take effect after you accept.

## Official docs

- Memory, CLAUDE.md and rules: https://code.claude.com/docs/en/memory
- Skills: https://code.claude.com/docs/en/skills
- Settings: https://code.claude.com/docs/en/settings
- Hooks: https://code.claude.com/docs/en/hooks
