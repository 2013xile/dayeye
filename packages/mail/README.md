# Dayeye Mail

Send plain-text mail with Go 1.27.5 and the standard library. Run `go get github.com/2013xile/dayeye/packages/mail@v0.1.0`. Before publication use the matching Eye release proxy.

```go
var sender mail.Mailer = mail.NewResendMailer(apiKey, from)
err := sender.Send(ctx, mail.Message{To: address, Subject: subject, Text: link})
```

Choose one sender at startup and reuse it across requests. Use plain mailbox addresses without display names. Keep credentials and verification links out of logs and version control. Applications own token generation, single-use checks and expiration.

- `mail.NewResendMailer(key, from)` uses the Resend HTTPS API.
- `mail.NewSMTPMailer(mail.SMTPConfig{Host: host, Port: port, User: user, Password: password, From: from})` uses implicit TLS on port 465 and requires STARTTLS on other ports. The default is 587. Messages use UTF-8 and quoted-printable encoding.
- `mail.NewFileMailer(path)` serializes messages to a mode 0600 file for local development. Use one sender per file in a private directory. The file contains working links.

Run `GOWORK=off CGO_ENABLED=0 go test ./...` and `GOWORK=off go test -race ./...`. Distribute [LICENSE](LICENSE), [THIRD_PARTY.md](THIRD_PARTY.md) and [NOTICES.txt](NOTICES.txt) with the software.
