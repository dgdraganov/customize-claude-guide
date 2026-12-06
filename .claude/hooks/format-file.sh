#!/usr/bin/env bash
# PostToolUse (Edit|Write): formats the file Claude just changed.
# Uses the project's local Prettier only, so it never downloads anything.
file=$(jq -r '.tool_input.file_path // ""' 2>/dev/null)
case "$file" in *.ts|*.tsx|*.js) ;; *) exit 0 ;; esac
prettier="${CLAUDE_PROJECT_DIR:-.}/node_modules/.bin/prettier"
[ -x "$prettier" ] || exit 0
"$prettier" --write "$file" >/dev/null 2>&1
exit 0
