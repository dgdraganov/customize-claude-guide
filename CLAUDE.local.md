# My local notes

<!--
  EXAMPLE: CLAUDE.local.md, personal instructions for this project.
  - Loaded at startup together with CLAUDE.md, and read right after it, so
    these notes are the last thing Claude reads at the root level.
  - Git-ignored (see .gitignore): it describes my machine and my habits,
    not the team's. Teammates have their own, or none.
  - It only exists in this checkout. To share personal notes across git
    worktrees, keep them in a file in your home folder and import it here
    instead, e.g. @~/.claude/acme-tasks-notes.md
-->

## My machine

- Linux, Go 1.27 (installed with gvm), Node 22, Docker 27.
- Another project's Postgres already runs on host port **5432**. Never stop,
  restart or connect to it. This project's database is the Docker one on
  **5433**.
- I always start Claude Code from the repo root. If hooks fail with
  "not found", the session was started elsewhere; tell me instead of
  working around it.

## How I work on this repo

- This repo is a guide to customizing Claude Code. When you change anything
  in `.claude/`, `.mcp.json` or a `CLAUDE.md`, update the matching guide in
  `README/` (`rules.README.md`, `settings.README.md`, …) and the main
  `README.md` in the same change.
- For Claude Code features, check the official docs at
  https://code.claude.com/docs before writing them up, and tell me which
  details you couldn't verify.
- I commit myself. Don't run `git commit` or `git push`; tell me when a
  change is ready and suggest a message.
- I run `make dev` in my own terminal. Don't start long-running servers
  unless I ask; if you need the API, check whether it's already up first.

## Preferences

- Keep summaries short: what changed, what was verified, what needs me.
- Show commands I should run myself with the `!` prefix so I can paste them.
