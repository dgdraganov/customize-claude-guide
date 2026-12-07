# Frontend (React + TypeScript)

<!--
  EXAMPLE: a nested CLAUDE.md.
  Loaded the first time Claude touches a file under frontend/, not at
  startup. It explains how this part works; the coding conventions live in
  .claude/rules/frontend/react.md and .claude/rules/testing.md.
-->

## Layout and data flow

```
src/api/tasks.ts       fetch wrapper + one function per endpoint, throws ApiError
       ↓
src/hooks/useTasks.ts  loads tasks, exposes addTask / toggleTask / removeTask
       ↓
src/App.tsx            wires the hook to the components
       ↓
src/components/        TaskForm, TaskList, TaskItem: props in, callbacks out
```

`src/types.ts` mirrors the Go JSON (`backend/internal/task/task.go`).
Styles are plain CSS in `src/index.css`. There's no router and no state
library; the app is small enough without them, so don't add one unasked.

## Commands

Run these from `frontend/` (or use the `make` targets from the root):

- `npm run dev`: Vite on http://localhost:5173
- `npm test`: Vitest, runs once (`vitest run`)
- `npx vitest run src/components/TaskForm.test.tsx`: one file
- `npm run lint`: ESLint + `prettier --check`
- `npm run build`: type-checks with `tsc`, then builds to `dist/`

## Gotchas

- The dev server proxies `/api` to `http://localhost:8080` (`vite.config.ts`).
  If the UI shows a network error, the Go backend isn't running: start it
  with `make backend` (and the database with `make db-up`).
- Tests run in jsdom with no backend. Mock `fetch` with `vi.stubGlobal` in
  API tests; components get `vi.fn()` props.
- `useTasks` actions resolve to `true`/`false` instead of throwing, and store
  the error message for the UI. `TaskForm` relies on that to keep the input
  when adding fails.
- `typecheck` isn't a separate script: `npm run build` runs `tsc` first.
