# Dayeye MFA

Use Go 1.27.5 with `go.laravel.com/db` and the matching Eye release proxy. Run `go get github.com/2013xile/dayeye/packages/mfa/totp@v0.1.0` for authenticator apps. Both packages ship in the same module.

- Import `github.com/2013xile/dayeye/packages/mfa` for encryption, recovery codes, `mfa.ErrInvalid` and the shared schema.
- Import `github.com/2013xile/dayeye/packages/mfa/totp` for TOTP verification, QR codes and `totp.Store`.

Append `mfa.Migration()` or create `mfa_factors` using `mfa.FactorsTable` in your migration. The primary key is `(subject_id, kind)`. The store manages only rows with `kind = 'totp'`. If you already applied the earlier single-column schema, migrate its primary key before using the new store. The migration name is unchanged.

```go
aead, err := mfa.NewAEAD(key)
if err != nil { return err }
store, err := totp.NewStore(d, aead, "Example")
if err != nil { return err }
setup, err := store.BeginSetup(ctx, "admin:"+id, email)
if err != nil { return err }
// Show setup.QRSvg and setup.Secret in the authenticated setup page.
// In the confirmation handler, return the recovery codes once.
codes, err := store.ConfirmSetup(ctx, "admin:"+id, code)
```

Keep the random 32-byte AES key outside the database and back it up separately. Use stable, namespaced subject IDs of up to 128 characters. Setup replaces only pending TOTP secrets. Protect setup and disable with authenticated sessions. Require fresh credentials and a valid second factor before calling `Disable`. Never log setup data or codes.

Use `store.Status` to decide whether to issue a short-lived challenge after password login. Rate limit attempts and call `method, ok, err := store.Verify(ctx, subjectID, code)`. Issue a full session only on success. The method is `totp` or `recovery`. Pass a transaction context from the same pool to commit verification and challenge consumption together.

The primitives work independently. `totp.GenerateSecret`, `totp.URI` and `totp.QRSvg` support offline provisioning. `totp.Verify` implements RFC 6238 with SHA-1, six digits, a 30-second period and one step of skew in either direction. Keep codes as strings. Persist the accepted step atomically. `mfa.GenerateRecoveryCodes(0)` returns eight plaintext codes and salted SHA-256 hashes. Store only the hashes and atomically replace them with the remaining list after `mfa.ConsumeRecoveryCode` succeeds.

## Test and redistribute

SQLite always runs. Set `TEST_DATABASE_URL` for PostgreSQL 16 and `TEST_MYSQL_URL` for MySQL 8.0.46 with permission to create and drop disposable schemas.

```sh
GOWORK=off CGO_ENABLED=0 go vet ./...
GOWORK=off CGO_ENABLED=0 go test -count=1 ./...
GOWORK=off CGO_ENABLED=1 go test -race -count=1 ./...
```

Distributed under [Apache-2.0](LICENSE). Include [THIRD_PARTY.md](THIRD_PARTY.md) and [NOTICES.txt](NOTICES.txt) in redistributions.
