---
slug: token
order: 13
group: packages
title: API Tokens (Token)
summary: Issue revocable personal or organization API tokens for CI, scripts, and integrations with packages/token.
---

## When to use API tokens vs device login

- **Device login (`cli login`)**: best for humans and interactive AI Agents authenticating through a browser without pasting long-lived secrets.
- **API tokens (`packages/token`)**: built for headless CI pipelines, webhooks, scheduled scripts, and server-to-server integrations.

## Personal and organization tokens in one clean model

`packages/token` works across SQLite, PostgreSQL, and MySQL using polymorphic ownership so it fits both single-team tools and multi-tenant SaaS apps:

- **Safe storage**: supports custom prefixes (such as `de_pat_` or `de_org_`), reveals plaintext only once on creation, and stores only the SHA-256 hash plus a masked display suffix.
- **Personal vs organization isolation**: distinguishes personal (`user`) and `org` / `project` tokens via `owner_type` and `owner_id` while recording `created_by` — revoking a departing employee's personal tokens will never break organization tokens they created.
- **Scopes & lifecycle**: supports optional `scopes`, expiration dates, throttled `last_used_at` tracking, instant revocation, and pruning of old records.
- **Ready-made UI**: reuse the `API Tokens` block from [Dayeye UI](/ui) for listing, creating, one-time copy reveal, and revocation confirmation.

## Have your Agent wire API token management

```prompt
Use Dayeye's official packages/token module to add <personal API tokens / organization API tokens> to this app, reusing the API Tokens UI block. Accept Authorization: Bearer tokens on protected API routes with <specific scopes or owner-level access>, and verify creation, one-time copy, authenticated requests, and immediate revocation locally.
```
