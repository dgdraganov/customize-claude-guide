---
name: new-api-endpoint
description: Scaffolds a new REST API endpoint with a route handler, input validation, and tests.
argument-hint: <METHOD> <path>   e.g. POST /users/:id/avatar
disable-model-invocation: true
---

<!--
  EXAMPLE: a user-invoked skill with arguments and a supporting file.
  - `disable-model-invocation: true` means Claude never triggers this on its
    own; it runs only when the user types /new-api-endpoint. Use this for
    workflows with side effects that you want to start deliberately.
  - `argument-hint` is shown in the slash-command autocomplete.
  - $ARGUMENTS is replaced with whatever the user types after the command.
  - Skills can bundle extra files; template.ts lives next to this SKILL.md.
-->

# Scaffold an API Endpoint

Create a new endpoint for: **$ARGUMENTS**

1. Parse the HTTP method and path from the arguments. If either is missing,
  ask the user for it before doing anything else.
2. Derive a handler name from the path, e.g. `POST /users/:id/avatar` → `createUserAvatar`.
3. Create `src/routes/<resource>/<handlerName>.ts` using the structure in
  [template.ts](template.ts):
  - Validate params and body with a `zod` schema.
  - Return typed JSON responses with correct status codes.
4. Register the route in `src/routes/index.ts`.
5. Create `src/routes/<resource>/<handlerName>.test.ts` covering:
  - the success case,
  - invalid input (400),
  - a missing resource (404), when the path has an `:id`.
6. Run the new tests and report the results.
