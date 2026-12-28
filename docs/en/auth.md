---
slug: auth
order: 6
title: Sign-In, SSO & Security
summary: Decide who can join, then add the sign-in method your team already uses.
prompts:
  - title: Connect company sign-in
    prompt: |
      Add Google sign-in to this Dayeye app with packages/sso. Show me the exact callback URL and environment variable names. Keep first-admin setup password-only. Bind accounts by issuer and subject, respect closed signup and reject email collisions. Test success, cancellation and replay with a fake provider.
  - title: Require a verified email
    prompt: |
      In this Dayeye app, connect Core auth.Policy to registration and protected actions. Use packages/mail with SMTP and packages/verify for single-use links. Start with local test delivery. Add a resend limit and test unverified access, expiry and reuse before enabling REQUIRE_EMAIL_VERIFICATION. Keep secrets out of Git and logs.
  - title: Add Feishu sign-in
    prompt: |
      Implement Feishu sign-in in this Dayeye app using the provider’s official docs. Separate reusable logic from routes following Dayeye packages/sso conventions. Document callback and secret setup, test denied access and identity conflicts, and draft a pull request for dayeye/packages/ for my review without publishing it.
---

## Decide who can join

The starter lets you create the first administrator and sign in with email and password. For additional accounts, ask your agent to build registration or invitations and connect [Core's signup policy](https://github.com/2013xile/dayeye/tree/main/core/auth). These settings take effect once the app checks them.

After testing mail delivery, apply both settings to the linked Cloud app.

```sh
eye env set ALLOW_SIGNUP=false REQUIRE_EMAIL_VERIFICATION=true
```

- Set `ALLOW_SIGNUP` to `true` for open registration. Keep it `false` for an invite-only team and give administrators a way to invite people.
- With `REQUIRE_EMAIL_VERIFICATION=true`, check that the person owns the address before allowing protected actions. Test mail delivery first.

## Choose the parts you need

Single sign-on (SSO) lets people use an existing work account. Ask your agent to install only the packages you want, connect them to your screens and server, then rebuild.

- `packages/sso` supports GitHub, Google and standard OpenID Connect (OIDC) providers such as Auth0, Okta, Keycloak and Authing.
- `packages/mail` sends email via SMTP or Resend.
- `packages/verify` creates expiring verification links and numeric one-time codes (OTP).
- `packages/mfa/totp` adds a second factor from an authenticator app, with backup recovery codes from `packages/mfa`.

> Keep one administrator signed in while testing a second account in a private window. Try an expired link and a wrong code too.

## Need another way to sign in?

For Feishu / Lark, WeCom, DingTalk, WeChat, SMS OTP or a passkey, you have three options.

1. Ask your agent to build it in your app. You own all the source.
2. Describe your use case in [GitHub Issues](https://github.com/2013xile/dayeye/issues).
3. Ask your agent to follow the `packages/` conventions, add tests and prepare a pull request you can review and submit.

See [Deploy & Env](/docs/deploy) for where to set variables and how to publish changes.
