# Dayeye Token

Issue API tokens on an existing `go.laravel.com/db` pool. Use Go 1.27.5 with the matching Eye release proxy and run `go get github.com/2013xile/dayeye/packages/token@v0.1.0`. Append `token.Migration()` to your migrations or create `api_tokens` using `token.TokensTable`.

```go
store, err := token.NewStore(d, token.WithDefaultPrefix("de_pat_"))
if err != nil { return err }
expiry := time.Now().Add(30 * 24 * time.Hour)
issued, err := store.Create(ctx, token.CreateInput{
    OwnerType: token.OwnerUser, OwnerID: userID, Name: "GitHub Actions CI",
    Scopes: []string{"build:read"}, ExpiresAt: &expiry,
})
if err != nil { return err }
// Send issued.Plaintext once over the authenticated connection.
```

The default prefix is `de_`. A store or per-token prefix must match `^[a-z0-9_]{2,16}_$`. Each token adds 32 random bytes encoded as unpadded URL-safe base64. Only the SHA-256 digest, prefix and final four characters are persisted for verification and display. Never log credentials. A nil expiry means no expiration. Times are stored in Unix seconds and returned in UTC.

Extract the credential with `token.BearerFromRequest(r)`, then call `store.Verify(ctx, plaintext)`. Reject missing credentials and verification errors. Check the owner's current permissions and require `t.HasScope("build:read")` for a scoped operation. Scopes are trimmed and deduplicated. Only exact matches and `*` grant access. An empty list makes `t.Unrestricted()` true but grants nothing through `HasScope`. Opt into inheriting owner permissions explicitly.

Successful verification updates last use at most every five minutes by default. Set `WithLastUsedInterval` to zero or less to update every time. Use `WithNow` for a test clock.

Use trusted owner type and ID values for `List`, `Revoke` and `RevokeByOwner` (up to 32 and 128 characters respectively). Names allow 255 characters. Set `CreatedBy` for attribution only. Revoking a user's tokens leaves tokens they created for organizations intact. List includes expired tokens, hides revoked tokens unless `IncludeRevoked` is set and returns the newest 50 by default (maximum 500). Repeated revocation returns `ErrNotFound`. Pass a transaction context from the same pool to include changes in an existing transaction. Call `store.Prune(ctx, cutoff)` to delete tokens expired or revoked strictly before the cutoff.

## Test and redistribute

SQLite always runs. Set `TEST_DATABASE_URL` for PostgreSQL 16 and `TEST_MYSQL_URL` for MySQL 8.0.46 with permission to create and drop disposable schemas.

```sh
GOWORK=off CGO_ENABLED=0 go vet ./...
GOWORK=off CGO_ENABLED=0 go test -count=1 ./...
GOWORK=off CGO_ENABLED=1 go test -race -count=1 ./...
```

Distributed under [Apache-2.0](LICENSE). Include [THIRD_PARTY.md](THIRD_PARTY.md) and [NOTICES.txt](NOTICES.txt) in redistributions.
