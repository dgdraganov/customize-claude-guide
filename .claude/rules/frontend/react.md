---
paths:
  - "frontend/src/**/*.{ts,tsx}"
---

# React + TypeScript Conventions

<!--
  EXAMPLE: a path-scoped rule using brace expansion.
  "*.{ts,tsx}" matches both .ts and .tsx files under frontend/src/.
-->

- TypeScript `strict` mode is on. Never use `any`; use `unknown` and narrow it.
- Function components only, with a named export and a `<Name>Props` interface.
- One component per file in `src/components/`, named after the component.
- All HTTP calls go through `src/api/tasks.ts`. Components and hooks never
  call `fetch` directly.
- State that talks to the API lives in hooks (`src/hooks/useTasks.ts`);
  components receive data and callbacks as props.
- Shared types live in `src/types.ts` and must match the Go JSON shapes.
- Accessibility: every input has a label or `aria-label`; icon-only buttons
  have an `aria-label`. Tests query elements by role or label, so this matters.
- Styling is plain CSS in `src/index.css`; use the existing CSS variables
  (`--accent`, `--muted`, …) instead of hard-coded colors.
- Formatting: no semicolons, single quotes, 100-character lines (Prettier,
  applied automatically by a hook).
