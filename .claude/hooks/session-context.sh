#!/usr/bin/env bash
# SessionStart: whatever this prints is added to Claude's context.
cd "${CLAUDE_PROJECT_DIR:-.}" || exit 0
echo "Current git branch: $(git branch --show-current 2>/dev/null)"
echo "Recent commits:"
git log --oneline -5 2>/dev/null

if docker compose ps --status running --services 2>/dev/null | grep -qx db; then
  echo "Database: running (Postgres via docker compose)"
else
  echo "Database: not running. Start it with 'make db-up' before running the backend."
fi
exit 0
