---
slug: databases
order: 6
group: guide
title: Databases
summary: Start zero-config with SQLite and move to PostgreSQL or MySQL whenever your team needs it.
---

## Start zero-config with SQLite

Dayeye starts with SQLite stored locally at `data/app.sqlite`. There is no database server to install or manage — for most internal tools, admin panels, and small-to-medium team apps, SQLite is fast, reliable, and trivial to back up.

## Switch to PostgreSQL or MySQL

When you are ready for a managed database, multi-instance deployment, or your company's existing PostgreSQL or MySQL cluster, ask your Agent to enable the driver and connect through `DATABASE_URL`:

```prompt
Configure this Dayeye app to support <PostgreSQL or MySQL> via DATABASE_URL. Show me a safe plan to verify the connection and migrate any existing data before touching our current database.
```

> Always back up your database before switching drivers or adding migrations, and have your Agent evolve schemas by appending new migrations rather than editing applied ones.
