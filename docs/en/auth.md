---
slug: auth
order: 6
title: Sign-In & Account Security
summary: Control who can sign up, wire official SSO or 2FA packages on demand, or add your own provider.
---

## Sign-up controls and email verification

The starter includes initial administrator setup and email/password sign-in. Tell your Agent how accounts should be controlled:

- `ALLOW_SIGNUP`: allow open self-registration, or keep it off for invite-only internal tools.
- `REQUIRE_EMAIL_VERIFICATION`: require users to verify their email before using protected features.

## Add official packages on demand

Dayeye keeps optional auth and security modules out of the blank starter until you actually need them:

- `packages/sso`: GitHub, Google, and standard OIDC providers (Auth0, Okta, Keycloak, Authing, etc.).
- `packages/mail` + `packages/verify`: email delivery via SMTP or Resend, plus expiring verification links and numeric OTP codes.
- `packages/mfa/totp`: authenticator-app two-factor authentication (2FA) with backup recovery codes.

```prompt
Use Dayeye's official packages to add <e.g. Google sign-in / GitHub sign-in / email verification / authenticator 2FA> to this app, with sign-up set to <invite-only / open registration>. Tell me which environment variables I need to configure, and keep all secrets out of code.
```

## Need a login provider that isn't built in yet?

If you need Feishu/Lark, WeCom, DingTalk, WeChat, SMS OTP, or Passkey, you have three clean paths:

1. **Ask your Agent to build it directly in your app**: you own 100% of the source code.
2. **Request it**: open a feature request in [GitHub Issues](https://github.com/2013xile/dayeye/issues).
3. **Contribute it back**: ask your Agent to organize the reusable logic under `dayeye/packages/` conventions and open a Pull Request.

```prompt
Follow the official documentation for <provider, e.g. Feishu / DingTalk / Passkey> and add it as a sign-in option in this Dayeye app. List the callback URL and environment variables I need to set, and keep secrets strictly in environment variables. Keep the integration modular in case we want to contribute it back to Dayeye.
```
