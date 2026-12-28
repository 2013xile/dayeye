---
slug: verify
order: 10
group: packages
title: Email Verification & OTP (Verify)
summary: Issue expiring verification links and numeric OTP codes with packages/verify across SQLite, PostgreSQL, and MySQL.
---

## Common flows

`packages/verify` manages expiring single-use verification tokens and numeric codes across SQLite, PostgreSQL, and MySQL:

- **Email verification links**: send a one-time link on sign-up and enforce verified accounts with `REQUIRE_EMAIL_VERIFICATION`.
- **Numeric OTP codes**: email sign-in codes, email-change confirmation, or step-up checks for sensitive actions.
- **Password reset links**: short-lived, single-use reset tokens that cannot be replayed.

Pair it with [Email Delivery (Mail)](/docs/mail) and add resend rate limits to prevent abuse.

## Have your Agent wire verification

```prompt
Use Dayeye's official packages/verify together with packages/mail to add <email verification links / OTP sign-in codes / password reset> to this app. Include sensible expiration times and resend rate limits, list the required environment variables, and verify the full flow locally using the file mailer.
```
