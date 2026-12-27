# Dayeye Audit

Use Go 1.27.5 and the matching Eye release proxy. Run `go get github.com/2013xile/dayeye/packages/audit@v0.1.0`. This module uses `go.laravel.com/db` directly and does not require Dayeye Core.

Append `audit.Migration()` or call `db.From(ctx).Schema().Create(ctx, "audit_logs", audit.LogsTable)` in a versioned migration. Share the application's existing pool.

```go
store := audit.NewStore(d)
err := store.Record(ctx, audit.Entry{
    ActorType: audit.ActorUser, ActorID: userID, ActorName: email,
    Action: "instance.create", TargetType: "instance", TargetID: id, TargetName: slug,
    Metadata: map[string]any{"template": template},
})
if err != nil { return err }
page, err := store.List(ctx, audit.Filter{ActorID: userID, Limit: 25})
```

IDs are assigned by the database. Record defaults to the current time and outcome `ok`. Supply RFC3339 timestamps with optional fractions. Storage uses UTC with nine fractional digits for consistent range comparisons. Pass the context from `db.Transaction(d.Context(ctx), ...)` to commit or roll back the audit entry with the change.

Use display names that will remain meaningful after deletion. Avoid secrets in names and metadata. Record masks nested JSON keys containing password, secret, token, cookie, authorization, api_key, apikey or private_key without regard to case. It cannot identify sensitive values in free text.

Check errors before using results. List combines exact filters and orders by descending ID. Pass the last ID of a nonempty page as BeforeID for the next page. The default limit is 50 and the maximum is 500. Use `store.Prune(ctx, cutoff)` to delete records strictly older than your retention cutoff and return the number deleted.

## Test and redistribute

SQLite always runs. Set `TEST_DATABASE_URL` for PostgreSQL 16 and `TEST_MYSQL_URL` for MySQL 8.0.46 with permission to create and drop disposable schemas.

```sh
GOWORK=off CGO_ENABLED=0 go vet ./...
GOWORK=off CGO_ENABLED=0 go test -count=1 ./...
GOWORK=off CGO_ENABLED=1 go test -race -count=1 ./...
```

Distributed under [Apache-2.0](LICENSE). Include [THIRD_PARTY.md](THIRD_PARTY.md) and [NOTICES.txt](NOTICES.txt) in redistributions.
