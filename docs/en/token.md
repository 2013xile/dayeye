---
slug: token
order: 13
group: packages
title: API Tokens (Token)
summary: Issue revocable personal or organization API tokens for CI, scripts, and integrations with packages/token.
---

## Personal and organization tokens

`packages/token` works across SQLite, PostgreSQL, and MySQL using polymorphic ownership so it fits both single-team tools and multi-tenant apps:

- **Safe storage**: supports custom prefixes (such as `de_pat_` or `de_org_`), returns plaintext only once on creation, and stores only the SHA-256 hash plus a masked display suffix.
- **Personal vs organization isolation**: distinguishes personal (`user`) and `org` / `project` tokens via `owner_type` and `owner_id` while recording `created_by`, so revoking a departing employee's personal tokens never affects organization tokens they created.
- **Scopes and lifecycle**: supports optional `scopes`, expiration dates, throttled `last_used_at` tracking, revocation, and pruning of old records.

## UI component and integration prompt

```ui
api-tokens
```

```prompt
Add <personal API token / organization API token> management to this Dayeye app: wire the official packages/token module on the backend, and run npx shadcn@latest add https://dayeye.dev/r/api-tokens.json to install and connect the API Tokens UI block. Accept Authorization: Bearer tokens on protected routes with <required scopes or owner-level access>, and verify creation, one-time copy, authenticated requests, and revocation locally.
```
