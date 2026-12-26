# Dayeye Verify

One-time links and numeric codes for Go 1.27.5 applications using `go.laravel.com/db`. The module does not depend on Dayeye Core. Use the matching pre-release proxy and run `go get github.com/2013xile/dayeye/packages/verify@v0.1.0`.

Append `verify.Migration()` to your migrations or call `db.From(ctx).Schema().Create(ctx, "verification_tokens", verify.TokensTable)` in a versioned migration. Share the existing pool and normalize subjects before calling the store.

```go
store := verify.NewStore(d, verify.WithOTPKey(key))
token, err := store.IssueLink(ctx, "verify_email", userID, time.Hour, time.Minute)
// On success, send the token in a link. In the confirmation handler:
subject, err := store.ConsumeLink(ctx, "verify_email", token)

// Send the code as text so leading zeros survive.
code, err := store.IssueOTP(ctx, "login_otp", phone, 6, 5*time.Minute, time.Minute, 3)
// In the confirmation handler:
err = store.VerifyOTP(ctx, "login_otp", phone, code)
```

Use a different purpose for each flow. Each purpose (up to 64 characters) and subject (up to 254) pair holds one current secret. Issuing a replacement overwrites it. Cooldown returns `ErrCooldown` while the last issuance is stored and too recent. Pass zero to allow immediate replacement. TTL must be positive. Times use Unix nanoseconds. Call `store.Cleanup(ctx)` periodically to delete spent and expired rows and their cooldown history. Apply separate request limits.

Link secrets are URL-safe and stored as SHA-256 digests. OTPs use 1–18 decimal digits (zero selects six) and a positive attempt limit. By default the code digest is scoped to the purpose and subject. Use `WithOTPKey` with a persistent random key kept outside the database to protect short codes against offline guessing. Changing the key invalidates outstanding codes. Never log secrets.

Check errors before using a result. Missing, expired, used and incorrect secrets return `ErrInvalid`. The last wrong code returns `ErrTooManyAttempts` and spends the code. To commit an account update and link consumption together, pass the context from `db.Transaction(d.Context(ctx), ...)`. Rolling back the transaction also rolls back token changes, including failed OTP attempts. Verify codes outside a transaction that would roll back on mismatch.

## Test and redistribute

SQLite always runs. Set `TEST_DATABASE_URL` for PostgreSQL 16 and `TEST_MYSQL_URL` for MySQL 8.0.46 with permission to create and drop disposable schemas.

```sh
GOWORK=off CGO_ENABLED=0 go vet ./...
GOWORK=off CGO_ENABLED=0 go test -count=1 ./...
GOWORK=off CGO_ENABLED=1 go test -race -count=1 ./...
```

Distributed under [Apache-2.0](LICENSE). Include [THIRD_PARTY.md](THIRD_PARTY.md) and [NOTICES.txt](NOTICES.txt) in redistributions.
