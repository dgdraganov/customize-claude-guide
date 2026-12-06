#!/usr/bin/env bash
# SessionStart: whatever this prints is added to Claude's context.
cd "${CLAUDE_PROJECT_DIR:-.}" || exit 0
echo "Current git branch: $(git branch --show-current 2>/dev/null)"
echo "Recent commits:"
git log --oneline -5 2>/dev/null
exit 0
