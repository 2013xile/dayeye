---
slug: auth
order: 6
title: Sign-In, SSO & Security
summary: Choose who can register and how users prove their identity.
---

## Control registration

The starter includes first administrator setup and password sign-in. When adding registration, connect the server to the built-in `auth.Policy` in Dayeye Core. Setting variables alone won’t create a registration page.

- `ALLOW_SIGNUP` controls whether users can register themselves.
- `REQUIRE_EMAIL_VERIFICATION` requires a verified address for protected actions.

## Use official packages

- `packages/sso` supports GitHub, Google and OpenID Connect (OIDC).
- `packages/mail` delivers messages. `packages/verify` generates single-use links and codes.
- `packages/mfa/totp` supports authenticator apps.

```prompt
Add <sign-in or verification method> using only the necessary Dayeye packages. Apply <registration and email verification rules> on the server. Keep administrator access working and test successful and rejected attempts.
```

## Add another provider

For Feishu/Lark, WeCom, DingTalk, SMS OTP or passkeys, build the integration in your repository or request it in [GitHub Issues](https://github.com/2013xile/dayeye/issues). To share it, contribute a module under `dayeye/packages/` via a pull request.

```prompt
Implement <provider or sign-in method> in this repository using its official documentation. List the required configuration keys, keep secrets on the server and test account linking, cancellation and replay attempts.
```
