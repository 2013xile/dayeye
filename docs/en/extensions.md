---
slug: extensions
order: 7
title: Databases & Extensions
summary: Start with a local file. Add a shared database, an activity history or an outside service when the work calls for it.
prompts:
  - title: Try PostgreSQL with a copy
    prompt: |
      Prepare this Dayeye app for PostgreSQL alongside SQLite. Add the driver in server/database.go, document DATABASE_URL with placeholders and rebuild. Back up SQLite, rehearse migration into a disposable database and compare counts and sign-in. Show rollback steps and wait before changing any live connection.
  - title: Record important changes
    prompt: |
      In this Dayeye project, use packages/audit to record changes to a business record. Ask me which action to start with. Append the migration, capture actor, action, target and time in the same transaction, and add an admin-only history view. Test denied access and rollback. Exclude secrets and private content.
  - title: Summarize a ticket safely
    prompt: |
      Add a server-side ticket summary to this Dayeye app. Ask which LLM API I use and check the Cloud outbound allowlist. Read LLM_API_KEY from the environment, keep it out of the browser and logs, and send only approved fields after checking access. Test with synthetic tickets and a mock API, including timeout and missing-key cases.
---

## When should you change databases?

SQLite works immediately. It keeps your records in `data/app.sqlite` by default. Start here for Cloud previews or a tool running on one server.

If many people write at once, or your team already shares a managed database, ask your agent to enable PostgreSQL or MySQL in your own deployment.

1. Back up the original database and test a restore.
2. Have the agent add the [matching driver](https://github.com/2013xile/dayeye/blob/main/templates/default/.agents/skills/develop/SKILL.md#database-drivers), rebuild and set `DATABASE_URL` for an empty test database.
3. Copy the records separately. Compare totals and try signing in before switching over.

```dotenv
DATABASE_URL=postgres://USER:PASSWORD@HOST:5432/DB_NAME
```

> Changing the address alone leaves your old records where they are. Cloud previews reserve `DATABASE_URL` and use SQLite.

## Know what changed and tell the right people

- Use `packages/audit` for a structured history of who changed which record and when.
- Use `packages/mail` to email the new owner after a ticket assignment is saved.

## Connect an API or a language model

Ask your agent to read `LLM_API_KEY` on the server. Put just that assignment in a private file and run `eye env set --from-file ~/.config/my-app.env` to sync it to Cloud. Keep the value out of chat, client code and logs.

In Cloud app settings, check Outbound network. Previews can reach only allowlisted destinations, and some previews have all outbound connections blocked. Try a mock response locally first.

## Need something else?

For file storage, role-based access control (RBAC), approvals or scheduled jobs, have your agent build the first use case in your project. You can also [open an issue](https://github.com/2013xile/dayeye/issues) or contribute a reusable package in a pull request.

See [Deploy & Env](/docs/deploy) for where to set variables and how to publish changes.
