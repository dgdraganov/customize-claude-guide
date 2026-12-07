# Rules — `.claude/rules/`

> **Note:** don't put a README inside `.claude/rules/` — every `.md` file under
> `.claude/rules/` (including subdirectories) is loaded as a rule. A README
> placed inside that folder would be injected into Claude's context.

## What are rules?

Rules are plain Markdown files containing instructions for Claude — coding
conventions, architecture decisions, workflows, "always/never do X". They are
the modular counterpart to `CLAUDE.md`: instead of one ever-growing file, you
split instructions into focused, topic-based files.

Rules come in two flavors:

| Kind | How it's defined | When it's loaded |
|---|---|---|
| **Always-on** | No frontmatter (or no `paths` field) | At session start, with the same priority as `.claude/CLAUDE.md` |
| **Path-scoped** | `paths:` frontmatter with glob patterns | Only when Claude reads/edits a matching file (Read, Write, Edit, or a read-like Bash command such as `cat`/`head` on a single file) |

## When to use rules

Use a rule when you have **standing instructions** that Claude should simply
*know* — not a procedure to run on demand.

- ✅ Coding style, naming conventions, preferred libraries
- ✅ Conventions that only apply to part of the codebase (tests, API layer, migrations, frontend) → path-scoped
- ✅ Splitting a large `CLAUDE.md` into maintainable pieces
- ✅ Sharing standards across repos via symlinks
- ❌ Multi-step procedures ("how to deploy", "how to scaffold an endpoint") → use a **skill**
- ❌ Personal, machine-specific notes → use `CLAUDE.local.md`
- ❌ Hard enforcement (blocking commands, permissions) → use **settings / hooks**; rules are guidance, not guarantees

### Rules vs. CLAUDE.md vs. skills

| | `CLAUDE.md` | Rules | Skills |
|---|---|---|---|
| Purpose | Project overview, key commands, top-level context | Focused, topic-based standing instructions | On-demand procedures / workflows |
| Loaded | Always | Always, or when matching files are touched | When invoked (by you or Claude) |
| Context cost | Every session | Every session, or only when relevant | Only the description until used |

## Where rules live

| Location | Scope |
|---|---|
| `.claude/rules/` | This project — commit it to share with the team |
| `~/.claude/rules/` | All your projects on this machine (personal) |

- User-level rules load **before** project rules, so project rules appear later
  in Claude's context. Neither set overrides the other.
- Files are discovered **recursively** — organize them freely. This repo
  uses:

  ```
  .claude/rules/
  ├── general.md
  ├── testing.md
  ├── backend/
  │   ├── go.md
  │   └── migrations.md
  └── frontend/
      └── react.md
  ```

- **Symlinks** are supported (circular links are handled gracefully):

  ```bash
  ln -s ~/shared-claude-rules .claude/rules/shared
  ln -s ~/company-standards/security.md .claude/rules/security.md
  ```

  A symlink pointing outside the project is treated like an external import:
  it only loads after you approve external imports for the project, and then
  only rules *without* `paths` are loaded.

## Configuration (frontmatter)

`paths` is the **only** field Claude Code reads from a rule. Any other field is
silently ignored, and the frontmatter is stripped before the rule enters
context.

| Field | Type | Required | Description |
|---|---|---|---|
| `paths` | YAML list or comma-separated string | No | Glob patterns that scope the rule to matching files |

```yaml
---
paths:
  - "src/api/**/*.ts"        # .ts files anywhere under src/api/
  - "src/**/*.{ts,tsx}"      # brace expansion is supported
  - "/*.md"                  # leading / = only the project root, not subfolders
---
```

If the YAML fails to parse, the frontmatter is ignored and the rule loads as
an always-on rule. Run `claude --debug` to see the error.

### Glob patterns

Patterns are relative to the directory that contains the rule's `.claude`
folder (for user-level rules: the session's working directory).

| Pattern | Matches |
|---|---|
| `**/*.ts` | `.ts` files anywhere |
| `src/**/*` | All files under `src/` |
| `*.md` | `.md` files anywhere |
| `/*.md` | `.md` files in the root only, not subfolders |
| `src/components/*.tsx` | `.tsx` files directly in `src/components/`, not subfolders |
| `src/**/*.{ts,tsx}` | `.ts` and `.tsx` files under `src/` |

- `[abc]` is a bracket expression. A malformed one matches nothing (the
  rule's other patterns still work). To match a literal `[`, escape it inside
  single quotes: `'photos \[2024/**'`.
- Each brace group multiplies the pattern count; a rule's `paths` list has a
  budget of 1,000 expanded patterns.

## Best practices

- **One topic per file**, named after the topic (`testing.md`, `security.md`).
- **Be specific and actionable:** "Use Vitest; never Jest" beats "write good tests".
- **Prefer path-scoped rules** for anything that isn't relevant everywhere —
  it keeps context lean and instructions relevant.
- **Keep rules short.** Long files dilute attention; move procedures into skills.
- **Commit project rules** so the whole team (and CI agents) share them.
- **Debug loading** with the `InstructionsLoaded` hook or `claude --debug`.

## Examples in this repo

| Rule | Kind | `paths` | Why it's scoped this way |
|---|---|---|---|
| [`general.md`](.claude/rules/general.md) | Always-on | — | The API contract and dependency policy matter in every task |
| [`backend/go.md`](.claude/rules/backend/go.md) | Path-scoped | `backend/**/*.go` | Go conventions are noise while editing React code |
| [`backend/migrations.md`](.claude/rules/backend/migrations.md) | Path-scoped | `backend/internal/db/migrations/*.sql` | Only relevant at the moment a migration is touched |
| [`frontend/react.md`](.claude/rules/frontend/react.md) | Path-scoped | `frontend/src/**/*.{ts,tsx}` | Brace expansion matches `.ts` and `.tsx` |
| [`testing.md`](.claude/rules/testing.md) | Path-scoped | `backend/**/*_test.go`, `frontend/src/**/*.test.{ts,tsx}` | One rule covering test files in both stacks |

Official docs: https://code.claude.com/docs/en/memory
