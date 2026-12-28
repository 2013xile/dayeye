---
slug: audit
order: 12
group: packages
title: Audit Logging (Audit)
summary: Record who changed what and when with packages/audit for debugging, accountability, and compliance.
---

## Track critical business actions

Once real users operate your app, you'll want a clear answer to "who changed this record?" or "who deleted that account?". `packages/audit` provides structured audit logging for SQLite, PostgreSQL, and MySQL:

- **Structured context**: captures actor, action, target, outcome, request ID, and IP address in the same database transaction as the business change.
- **Auto-redaction & snapshots**: strips common sensitive keys (passwords, tokens) from `metadata` automatically and keeps target display names even if the record is later deleted.
- **Cursor pagination & pruning**: built-in reverse-chronological pagination and retention cleanup.

## Have your Agent wire audit logs and a viewer page

```prompt
Use Dayeye's official packages/audit module to record <key actions to audit, e.g. role changes, record deletions, or data exports> in this app, and add an admin Audit Log page with filtering by action or actor and cursor pagination.
```
