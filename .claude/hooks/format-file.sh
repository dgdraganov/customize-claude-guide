#!/usr/bin/env bash
# PostToolUse (Edit|Write): formats the file Claude just changed.
# - Go files: gofmt
# - Frontend files: the frontend's own Prettier (never downloads anything)
file=$(jq -r '.tool_input.file_path // ""' 2>/dev/null)
[ -f "$file" ] || exit 0
root="${CLAUDE_PROJECT_DIR:-.}"

case "$file" in
  *.go)
    command -v gofmt >/dev/null && gofmt -w "$file"
    ;;
  */frontend/*.ts | */frontend/*.tsx | */frontend/*.css | */frontend/*.json)
    # Run from frontend/ so Prettier picks up .prettierrc and .prettierignore.
    prettier="$root/frontend/node_modules/.bin/prettier"
    [ -x "$prettier" ] && (cd "$root/frontend" && "$prettier" --write --log-level warn "$file") >/dev/null 2>&1
    ;;
esac
exit 0
