# Output styles — `.claude/output-styles/`

## What is an output style?

An output style is a set of instructions that changes **how Claude responds
for a whole session**: its role, tone and response format. It's sent with
every request, so you don't have to repeat "be brief" or "explain why" in
each prompt.

An output style is an instruction, not a guarantee. For things that must
always happen, use a hook; for what Claude should know about the project,
use `CLAUDE.md`.

## Output style or another feature?

| You want | Use |
|---|---|
| Every response in a certain voice, length or format, or Claude in a different role | **An output style** |
| Claude to know the project's conventions, commands and structure | `CLAUDE.md` and rules |
| Instructions for one kind of task (a review, a release) | A skill |
| Something to happen every time without exception | A hook |
| A helper with its own prompt, tools and model | A subagent |
| An extra instruction for one launch | `claude --append-system-prompt "…"` |

They combine: `CLAUDE.md` says *what* Claude should know, the output style
says *how* it talks, hooks guarantee the rest.

## Built-in styles

| Style | What changes |
|---|---|
| `default` | No style: Claude Code's standard software-engineering prompt |
| `Proactive` | Starts work right away and makes reasonable assumptions instead of asking about routine decisions. Doesn't change your permission mode |
| `Concise` | Leads with the result; no preamble, narration or recap. Still complete for errors, warnings and anything you ask to expand |
| `Explanatory` | Adds short `★ Insight` blocks explaining the choices behind the code |
| `Learning` | Explanatory, plus it leaves small `TODO(human)` pieces of code for you to write |

## Choosing a style

| How | Notes |
|---|---|
| `/output-style concise` | Switches immediately; with no argument it lists the styles. Ignores case |
| `/config` → **Output style** | Same, from a menu |
| `"outputStyle": "Explanatory"` in a settings file | Must match the style's name exactly, including case |

- The command and the menu save your choice to **`.claude/settings.local.json`**,
  so a style is a personal choice by default, not a team setting.
- For a default across all projects, set `outputStyle` in `~/.claude/settings.json`.
  A project's settings take precedence over it.
- A switch applies from your **next message**.
- Style *files* are read when Claude Code starts: after creating or editing
  one, restart Claude Code.

## Where custom styles live

| Location | Scope |
|---|---|
| `.claude/output-styles/*.md` | This project (commit it to share) |
| `~/.claude/output-styles/*.md` | All your projects |
| Managed settings directory, `.claude/output-styles/` | Organization |
| A plugin's `output-styles/` folder | Where the plugin is enabled |

Project styles load from every `.claude/output-styles/` between the working
directory and the repository root; with duplicate names, the closest wins.

## Configuration (frontmatter)

All fields are optional and use hyphenated lowercase names. A misspelled field
is silently ignored.

| Field | Default | Description |
|---|---|---|
| `name` | The file name | Name shown in the picker and used by `/output-style` |
| `description` | — | Shown in the `/config` picker |
| `keep-coding-instructions` | `false` | `true` keeps Claude Code's built-in software-engineering instructions alongside your style |
| `force-for-plugin` | `false` | Plugin styles only: apply automatically when the plugin is enabled |

### `keep-coding-instructions`: the important one

| Value | Claude gets | Use for |
|---|---|---|
| `true` | Claude Code's engineering instructions **plus** your style | Changing how Claude *communicates* while it codes the same way |
| `false` (default) | Your style **instead of** the engineering instructions | Turning Claude into something else: a writer, an analyst, a tutor |

Forgetting `true` on a coding-oriented style is a common mistake: Claude
loses its guidance on scoping changes, writing comments and verifying work.

### Scope

Styles apply to the main conversation and to forks. Other subagents use
their own system prompt, so a style doesn't change how they respond. The
`code-reviewer` in this repo answers in its own format whatever style is on.

## Examples in this repo

| Style | `keep-coding-instructions` | Why |
|---|---|---|
| [`Go for TS devs`](../.claude/output-styles/go-for-ts-devs.md) | `true` | Claude keeps coding normally and adds a short `◆ Go ↔ TS` block mapping the Go it wrote to TypeScript ideas (errors as values, pointers as optional fields, `context.Context` vs `AbortSignal`). For frontend developers working on the API |
| [`Docs writer`](../.claude/output-styles/docs-writer.md) | `false` | Claude becomes the technical writer for this repo's guides: plain language, tables, claims checked against the docs, no application-code changes |

Try them: restart Claude Code (style files are read at startup), run
`/output-style` with no argument or `/config` → **Output style**, and pick one.

- With **Go for TS devs**: *"add a GET /api/tasks/{id} endpoint"*. The answer
  ends with a `◆ Go ↔ TS` block.
- With **Docs writer**: *"the rules guide doesn't explain symlinks well;
  improve it"*. Only Markdown changes, with a list of changed files at the end.
- Switch back with `/output-style default`.

## Best practices

- **Change the voice, not the knowledge.** Project facts belong in
  `CLAUDE.md`; a style should work on any project with similar needs.
- **Set `keep-coding-instructions: true`** unless Claude truly isn't coding.
- **Keep it short and concrete.** Show the exact format you want (like the
  `◆ Go ↔ TS` block) instead of describing it.
- **Leave the choice to each person.** Commit styles to share them, but
  don't force one in the shared `settings.json`.
- **Mind the cost:** longer response formats (Explanatory, Learning) use more
  output tokens; Concise uses fewer.

Official docs: https://code.claude.com/docs/en/output-styles
