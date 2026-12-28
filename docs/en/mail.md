---
slug: mail
order: 9
group: packages
title: Email Delivery (Mail)
summary: Send transactional emails via SMTP or Resend with packages/mail, plus local file output for dev testing.
---

## Three delivery backends, zero dev friction

`packages/mail` is Dayeye's lightweight email package with three built-in transports:

- **Local file mailer**: write emails to a local folder during development so you can inspect subjects, bodies, and links without configuring an external mail server first.
- **SMTP**: works with Postmark, Amazon SES, corporate mail servers, or any standard SMTP relay.
- **Resend**: send production emails with a single API key.

> Keep SMTP passwords and Resend API keys strictly in `.env` locally or environment variables in production — never commit them to Git.

## Have your Agent wire email delivery

```prompt
Use Dayeye's official packages/mail module to add email delivery to this app. Use the local file mailer in development and <SMTP or Resend> in production. List the environment variables I need to configure and wire it into <the business event that should send an email, e.g. inviting a teammate or new ticket notification>.
```
