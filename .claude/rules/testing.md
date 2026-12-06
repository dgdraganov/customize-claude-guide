---
paths:
  - "src/**/*.test.ts"
  - "tests/**/*.ts"
---

# Testing Conventions

<!--
  EXAMPLE: a path-scoped rule.
  The `paths` frontmatter makes this rule conditional: Claude only loads it
  when it works with files matching one of these glob patterns. This keeps
  context lean — test conventions aren't needed while editing a README.
-->

- Use Vitest (`describe` / `it` / `expect`); don't introduce Jest or other runners.
- Place unit tests next to the code they cover: `foo.ts` → `foo.test.ts`.
- Name tests by behavior: `it('returns 404 when the user does not exist')`.
- Follow Arrange / Act / Assert, separated by blank lines.
- Mock only at system boundaries (network, filesystem, clock) — never mock the unit under test.
- Every bug fix must come with a regression test that fails without the fix.
- Run a single file with `npx vitest run path/to/file.test.ts`.
