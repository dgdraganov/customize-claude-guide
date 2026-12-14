---
name: write-commit-message
description: Writes a Conventional Commits message for the currently staged changes. Use when the user asks to commit, write a commit message, or describe staged changes.
allowed-tools: Bash(git diff *) Bash(git status) Bash(git log *)
---

<!--
  EXAMPLE: a model-invoked skill.
  Claude sees only the `name` and `description` up front and loads the full
  body when a request matches the description — so the description should say
  both WHAT the skill does and WHEN to use it. It can also be run manually
  with /write-commit-message.
  `allowed-tools` lets the skill run these commands without permission prompts.
-->

# Write a Commit Message

1. Run `git diff --staged` to see what will be committed. If nothing is staged,
  tell the user and stop.
2. Run `git log --oneline -10` to match the repository's existing style.
3. Write the message in Conventional Commits format:

  ```
  <type>(<optional scope>): <summary>

  <optional body: what changed and why, wrapped at 72 chars>
  ```

  - `type` is one of: `feat`, `fix`, `docs`, `refactor`, `test`, `chore`, `perf`.
  - The summary is imperative ("add", not "added"), lowercase, no trailing period, ≤ 50 chars.
  - Add a body only when the *why* isn't obvious from the summary.
  - Mark breaking changes with `!` after the type and a `BREAKING CHANGE:` footer.
  - Never add a `Co-Authored-By:` trailer for Claude (for example
    `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`) or any other
    AI attribution line. The message ends with the body or footer.
    (`attribution.commit` in `.claude/settings.json` enforces this for
    every commit, not only the ones this skill writes.)
4. Show the message to the user and ask before running `git commit`.
