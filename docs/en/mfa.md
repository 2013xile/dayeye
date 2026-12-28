---
slug: mfa
order: 11
group: packages
title: Two-Factor Auth (MFA / TOTP)
summary: Protect accounts with authenticator-app TOTP codes and backup recovery codes using packages/mfa/totp.
---

## Add a second layer of account security

`packages/mfa` and its subpackage `packages/mfa/totp` provide complete authenticator-app 2FA:

- **Local SVG QR codes**: works with Google Authenticator, 1Password, Apple Passwords, and any standard TOTP app — zero external QR services.
- **Encrypted secret storage**: TOTP secrets are encrypted via `mfa.NewAEAD` using an external encryption key kept in environment variables.
- **Backup recovery codes**: generates 8 single-use recovery codes during enrollment so users aren't locked out if they lose their phone.
- **Ready-made UI**: reuse the `Two-Factor Dialog` block directly from [Dayeye UI](/ui).

## Have your Agent enable 2FA

```prompt
Use Dayeye's official packages/mfa and packages/mfa/totp to add authenticator-app 2FA with backup recovery codes for <admin accounts / all users> in this app. Reuse the Two-Factor Dialog UI block, tell me which encryption key environment variable to set, and verify enrollment, sign-in verification, and disabling locally.
```

> Need SMS OTP or Passkeys later? Your Agent can extend `packages/mfa` directly, or you can request/contribute it via [GitHub Issues](https://github.com/2013xile/dayeye/issues).
