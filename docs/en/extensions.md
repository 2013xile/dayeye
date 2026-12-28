---
slug: extensions
order: 7
title: Databases & Extensions
summary: Choose a database, record changes and connect external services.
---

## Keep SQLite or switch databases

SQLite works out of the box and stores records in `data/app.sqlite`. For PostgreSQL or MySQL, add the matching driver in `server/database.go`, rebuild and set `DATABASE_URL` in `.env`. Changing the URL leaves existing records in SQLite.

```prompt
Prepare a switch to <PostgreSQL or MySQL> using an empty test database. Add the driver and verify migrations with DATABASE_URL. Show me how to back up, transfer and compare records before changing the original database.
```

## Record changes and send email

Use the official `packages/audit` to record who changed a record in the same transaction. Send notifications with `packages/mail` after the transaction succeeds.

## Connect an API or language model

Keep credentials such as `LLM_API_KEY` in an untracked `.env` file. Read them only on the server and keep them out of chat, browser code and logs.

```prompt
Connect <API or model> to <action> on the server. Read the key from <variable name>, send only the required fields and set a timeout. Test success, errors and timeouts with mock responses.
```

For other capabilities, ask your agent to implement the first use case locally, open a [GitHub Issue](https://github.com/2013xile/dayeye/issues) or submit a reusable package with tests in a pull request.
