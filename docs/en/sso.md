---
slug: sso
order: 8
group: packages
title: Single Sign-On (SSO)
summary: Add GitHub, Google, or standard OIDC sign-in with packages/sso — or have your Agent add another provider.
---

## Supported providers

`packages/sso` is Dayeye's opt-in single sign-on module with three built-in providers:

- **GitHub**: great for developer tools and open-source teams.
- **Google**: ideal for Google Workspace or standard Google accounts.
- **Standard OIDC**: works with Auth0, Okta, Keycloak, Authing, Microsoft Entra, and any standard OpenID Connect provider.

Pair it with `ALLOW_SIGNUP` to control whether first-time SSO sign-ins can create new accounts or are restricted to existing/invited users.

## UI component and integration prompt

```ui
auth-flow
```

```prompt
Add <GitHub / Google / OIDC provider> single sign-on to this Dayeye app: wire official packages/sso on the backend, and install or extend the sign-in screen (npx shadcn@latest add https://dayeye.dev/r/auth-flow.json) with the provider button on the frontend. Set sign-up to <invite-only / auto-create on first sign-in>, list the callback URL and environment variables I need to configure, and keep all secrets out of code.
```

## Need Feishu, WeCom, DingTalk, or Passkey?

If your team uses a provider that isn't built in yet, you have three clean paths:

1. **Have your Agent build it directly in your app**: you own 100% of the source code.
2. **Request it**: share your use case in [GitHub Issues](https://github.com/2013xile/dayeye/issues).
3. **Contribute it back**: ask your Agent to structure it following `packages/sso` conventions and open a Pull Request to `dayeye/packages/`.

```prompt
Follow the official documentation for <Feishu / WeCom / DingTalk / Passkey> and add it as a sign-in option in this Dayeye app. List the callback URL and environment variables I need, keep secrets strictly in environment variables, and keep the module self-contained so it could be contributed back to Dayeye later.
```
