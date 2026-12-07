---
paths:
  - "backend/internal/db/migrations/*.sql"
---

# Database Migrations

<!--
  EXAMPLE: a narrowly scoped rule.
  It only loads when Claude touches a migration file, which is exactly when
  these instructions matter.
-->

- **Never modify a migration that already exists.** It may have run on
  someone's database. To change the schema, add a new file.
- Name new files with the next number and a short description:
  `0002_add_task_due_date.sql`. Migrations run in file-name order.
- Each file runs in a single transaction, so keep it to one logical change.
- Mirror database constraints in Go validation (for example, the title length
  check in `task.NormalizeTitle` matches the `CHECK` on `tasks.title`).
- After adding a migration, update `PostgresStore` queries and `taskColumns`
  if the `tasks` columns changed, then ask the user before running `make migrate`.
