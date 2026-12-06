#!/usr/bin/env bash
# PreToolUse (Bash): blocks destructive commands before they run.
# Exit 2 = block the tool call; stderr is sent to Claude as the reason.
cmd=$(jq -r '.tool_input.command // ""' 2>/dev/null)
if grep -Eq '(^|[;&|[:space:]])rm[[:space:]]+-[a-zA-Z]*(rf|fr)|git[[:space:]]+push[[:space:]].*(--force|-f([[:space:]]|$))|DROP[[:space:]]+(TABLE|DATABASE)' <<<"$cmd"; then
  echo "Blocked by .claude/hooks/block-dangerous-bash.sh: '$cmd' is destructive. Ask the user to run it themselves." >&2
  exit 2
fi
exit 0
