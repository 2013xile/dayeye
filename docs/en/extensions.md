---
slug: extensions
order: 7
title: Databases & Extensions
summary: Start zero-config with SQLite, move to PostgreSQL or MySQL anytime, or wire audit logs, mail, and AI APIs.
---

## Start with SQLite, move to PostgreSQL or MySQL anytime

Dayeye starts with SQLite (`data/app.sqlite`) so you can run with zero setup. For most internal tools and small-to-medium team apps, SQLite is fast, simple, and plenty.

When you need a managed database, shared instances, or an existing enterprise database, ask your Agent to switch to PostgreSQL or MySQL via `DATABASE_URL`:

```prompt
Configure this Dayeye app to support <PostgreSQL or MySQL> via DATABASE_URL. Show me a safe plan to verify the connection and migrate any existing data before touching our current database.
```

## Audit logs, email, and external APIs / LLMs

- **Audit logs & email**: ask your Agent to wire official `packages/audit` (track who changed what and when) and `packages/mail` (transactional notifications).
- **External APIs or LLMs**: keep keys like `OPENAI_API_KEY` in `.env` and call them strictly from the backend — never paste secrets into chat or frontend code.

```prompt
Integrate <external API or LLM and what it should do> into the backend of this Dayeye app. Read the key from <ENV_VAR_NAME> without hardcoding secrets, wire the UI and error states cleanly, and verify the end-to-end flow.
```

## Need something else?

Whether it's file uploads, granular RBAC, scheduled jobs, approval flows, or webhooks, ask your Agent to build it right in your repo — or open a request in [GitHub Issues](https://github.com/2013xile/dayeye/issues) or submit a PR for a reusable package.
