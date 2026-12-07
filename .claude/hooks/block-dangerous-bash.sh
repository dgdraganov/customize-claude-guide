#!/usr/bin/env bash
# PreToolUse (Bash): blocks destructive commands before they run.
# Exit 2 = block the tool call; stderr is sent to Claude as the reason.
cmd=$(jq -r '.tool_input.command // ""' 2>/dev/null)
patterns=(
  '(^|[;&|[:space:]])rm[[:space:]]+-[a-zA-Z]*(rf|fr)'        # rm -rf
  'git[[:space:]]+push[[:space:]].*(--force|-f([[:space:]]|$))' # force push
  'DROP[[:space:]]+(TABLE|DATABASE)'                          # dropping data
  'docker[[:space:]]+compose[[:space:]]+down[[:space:]].*-v'  # deletes the Postgres volume
)
for pattern in "${patterns[@]}"; do
  if grep -Eq "$pattern" <<<"$cmd"; then
    echo "Blocked by .claude/hooks/block-dangerous-bash.sh: '$cmd' is destructive. Ask the user to run it themselves." >&2
    exit 2
  fi
done
exit 0
