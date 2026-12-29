---
slug: mfa
order: 11
group: packages
title: Two-Factor Auth (MFA / TOTP)
summary: Protect accounts with authenticator-app TOTP codes and backup recovery codes using packages/mfa/totp.
---

## Capabilities

`packages/mfa` and its subpackage `packages/mfa/totp` provide authenticator-app two-factor authentication:

- **Local SVG QR codes**: works with Google Authenticator, 1Password, Apple Passwords, and any standard TOTP app without external QR services.
- **Encrypted secret storage**: TOTP secrets are encrypted via `mfa.NewAEAD` using an external encryption key kept in environment variables.
- **Backup recovery codes**: generates 8 single-use recovery codes during enrollment so users can still sign in if they lose their phone.

## UI component and integration prompt

```ui
two-factor-dialog
```

```prompt
Add authenticator-app 2FA with backup recovery codes for <admin accounts / all users> in this Dayeye app: wire official packages/mfa and packages/mfa/totp on the backend, and run npx shadcn@latest add https://dayeye.dev/r/two-factor-dialog.json to install and connect the 2FA Setup Dialog on the frontend. Tell me which encryption key environment variable to set, and verify enrollment, sign-in verification, and disabling locally.
```

> Need SMS OTP or Passkeys later? Your Agent can extend `packages/mfa` directly, or you can request/contribute it via [GitHub Issues](https://github.com/2013xile/dayeye/issues).
