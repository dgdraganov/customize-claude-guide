# Code Style

<!--
  EXAMPLE: an always-on rule.
  Files in .claude/rules/ WITHOUT `paths` frontmatter are loaded into context
  at the start of every session, just like CLAUDE.md. Use them to split a
  large CLAUDE.md into focused, topic-based files.
-->

- Use TypeScript with `strict` mode; never use `any` — prefer `unknown` and narrow it.
- Use 2-space indentation, single quotes, and no semicolons (enforced by Prettier).
- Prefer named exports over default exports.
- Keep functions small and single-purpose; extract helpers once a function exceeds ~40 lines.
- Use `camelCase` for variables and functions, `PascalCase` for types and classes,
  and `SCREAMING_SNAKE_CASE` for module-level constants.
- Handle errors explicitly — don't swallow exceptions with empty `catch` blocks.
- Run `npm run lint` before declaring a task complete.
