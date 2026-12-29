# Dayeye Core

Six Go packages for business applications and CLIs. Use Go 1.27.5 or newer. The module has no workspace or local replacement requirements. Once a version is available, add the imports you use and run `go mod tidy`, or get a package directly.

```sh
go get github.com/2013xile/dayeye/core/cli
```

The root package is a module anchor. All functions live in subpackages. Importing `config` or `cli` leaves the database drivers, chi and Huma out of your binary.

## Load configuration

```go
type Settings struct {
    Addr    string
    DataDir string `koanf:"data_dir"`
    DB      struct{ Port int }
}

cfg, err := config.Load(Settings{Addr: "127.0.0.1:8080"}, config.Options{
    File: "app.toml", EnvFile: ".env",
})
```

Pass a defaults struct. Settings load in order from struct defaults through optional `EmbeddedTOML` bytes, `File` (TOML or YAML), `EnvFile` (dotenv), process environment and `Overrides` (explicit flags). Later values win. Loading leaves the process environment unchanged. Missing files are ignored by default. Strict mode requires `File` to exist when specified and rejects unknown keys, including those in embedded TOML. Normalize can convert individual values before decoding. Parsing, conversion and `Validate() error` failures are returned. Use lower-case file keys and `koanf` tags for custom names. The example accepts `ADDR`, `DATA_DIR` and `DB_PORT`.

## Structured logs

Initialize `github.com/2013xile/dayeye/core/log` once at startup and use standard `log/slog` in business code.

```go
if _, err := log.Init(log.FromEnv()); err != nil {
    return err
}
slog.Info("server starting")
log.FromContext(ctx).Info("order created", "order_id", id)
```

`LOG_LEVEL` accepts debug, info (default), warn and error. `LOG_FORMAT` accepts text (default) and json. Output goes to stderr unless you pass a writer in `log.Config`. Sensitive field names are masked even inside groups. Never put secrets in paths, message strings, error text or opaque values.

`NewRouter` echoes a safe `X-Request-Id` or generates one. Read it with `log.RequestID(ctx)`. Use `server.ClientIP(r)` for the direct peer or configure `RouterOptions.TrustedProxies` with forwarding proxy IPs or CIDRs. The router limits request bodies to 1 MiB by default. Set `MaxBodyBytes` to a positive byte count or a negative value to disable the limit. Enable `HSTS` for HTTPS deployments. Access records include method, path without the query, status, bytes and duration in milliseconds. Successful health checks use debug. Client and server errors use warn and error. Panics are logged and return a generic 500 if the response has not started.

## Open a database and persist sessions

```go
d, err := db.Open("sqlite:data/app.sqlite", sqlite.Driver)
if err != nil {
    return err
}
defer d.Close()
if err := db.Migrate(ctx, d, migrations); err != nil {
    return err
}

store, err := auth.NewSessionStore(ctx, d)
if err != nil {
    return err
}
sessions := scs.New()
sessions.HashTokenInStore = true
sessions.Store = store
```

Use `github.com/2013xile/dayeye/core/db` for the helpers, a slice of `Migration` values from `go.laravel.com/db` for migrations and `github.com/alexedwards/scs/v2` for the session manager. Each call to `Open` returns a separate pool. Import `go.laravel.com/db/sqlite` for this example. Pass only the drivers you need, such as `postgres.Driver` from `go.laravel.com/db/postgres` or `mysql.Driver` from `go.laravel.com/db/mysql`. SQLite snapshots use a read-only connection. PostgreSQL accepts `postgres://` and `postgresql://` URLs. MySQL accepts `mysql://user:password@host:3306/database`. Use TLS for remote databases. In migration callbacks obtain `d := db.From(ctx)`, use `d.Schema().Create` or `Alter` and specify key lengths with `t.String("id").Length(64)`. MySQL DDL commits implicitly. Back up before changes.

Use `db.OpenWithPool` and `db.PoolConfig` to override pool settings. Network databases default to 25 open connections, 10 idle, a 30-minute lifetime and a five-minute idle timeout. SQLite file databases default to one connection and use WAL and a five-second busy timeout. New parent directories use mode 0700. Call `db.Snapshot(ctx, sourcePath, newPath)` to copy a live database, including committed WAL changes, into a new private file.

The session store supports SQLite, PostgreSQL and MySQL. It creates the sessions table and expiry index and rejects expired sessions immediately. Run `store.RunCleanup(ctx, 5*time.Minute)` in an application-owned goroutine. Cleanup logs database failures and retries on the next tick. Cancel the context before closing the pool. Mount `sessions.LoadAndSave` on the relevant routes. Keep cookie and token hashing settings consistent across restarts.

Use `auth.HashPassword` and `auth.VerifyPassword(hash, password)` for bcrypt. Check unknown accounts against `auth.DummyHash()` and always reject them. `auth.NewLimiter(attempts, window)` limits each key in memory. Pass authenticated principals via `WithActor` and `Actor[T]`. Each limiter tracks at most 10,000 active keys. At capacity a new key evicts the least recently admitted key.

Embed `auth.Policy` with the tag `koanf:",squash"` to expose flat `allow_signup` and `require_email_verification` keys. Set defaults explicitly. The zero value disables signup and permits unverified access. Call `CheckSignup()` before creating an account and `NeedsVerification(verified)` before a protected action. These return `auth.ErrSignupDisabled` and `auth.ErrEmailUnverified` respectively when access is denied.

## Optional modules

For federated sign-in, add `github.com/2013xile/dayeye/packages/sso` and its `github` or `oidc` subpackage. For Resend, SMTP or private file delivery, use `github.com/2013xile/dayeye/packages/mail`. For one-time links and numeric codes, use `github.com/2013xile/dayeye/packages/verify`. These are independent Go modules. Core has no OAuth or OIDC dependency.

## Serve a typed API and SPA

```go
r, err := server.NewRouter(server.RouterOptions{
    TrustedOrigins: []string{"https://app.example.org"},
})
if err != nil {
    return err
}
api := server.NewAPI(r, huma.DefaultConfig("Orders", "1.0.0"))
registerOrders(api)
if err := server.MountSPA(r, distFS); err != nil {
    return err
}
return server.ListenAndServe(ctx, server.Config{}, r)
```

Register Huma handlers on the returned API. Its default contract is available at `/openapi.json`. Cross-origin protection uses the standard library. Reserve `BypassPatterns` for routes that independently authenticate bearer credentials and ignore cookies. Supply a filesystem rooted at the build output with `index.html` and fingerprinted files under `assets/`. Missing API routes and assets return 404. The router negotiates compression for text, JSON and SVG responses with an explicit content type. Event streams and binary files pass through unchanged. Fingerprinted assets are immutable for one year. The HTML shell defaults to `no-cache` and respects a cache policy set by the application.

Set `ADDR` for TCP (default `127.0.0.1:8080`) or `SOCKET` for a Unix socket in a private directory. A socket takes precedence. The matching `Config` fields override the environment. Context cancellation, SIGINT and SIGTERM allow active requests to finish within the shutdown timeout, ten seconds by default.

## Mount an OpenAPI CLI

```go
err := cli.MountOpenAPI(root, specJSON, cli.Options{
    BaseURL: "https://api.example.org",
    AuthProvider: func(req *http.Request) error {
        req.Header.Set("Authorization", "Bearer "+token)
        return nil
    },
})
```

Supply a Cobra parent, OpenAPI 3.1 JSON and optionally an HTTP client. The first tag becomes a group and the operation ID supplies the command name. For example, `list-orders` under `orders` becomes `orders list`. Path arguments follow URL order. Query, header and scalar JSON properties become flags. Local schema references, required fields and enums are supported. Use `--body-file -` to read complex JSON from stdin or `--body-file FILE` to read a file. Use `--json` to retain the complete response structure.

## Test and redistribute

Run these commands inside this module. Set `TEST_DATABASE_URL` to a dedicated PostgreSQL database with schema creation privileges to include PostgreSQL tests. Set `TEST_MYSQL_URL` to a dedicated MySQL account with permission to create and drop databases. Both Core DB and auth tests use disposable schemas on PostgreSQL 16 and MySQL 8.0.46. SQLite tests always run. The race detector requires cgo.

```sh
GOWORK=off CGO_ENABLED=0 go vet ./...
GOWORK=off CGO_ENABLED=0 go test -count=1 ./...
GOWORK=off CGO_ENABLED=1 go test -race -count=1 ./...
```

Dayeye Core is available under [Apache-2.0](LICENSE). Include [THIRD_PARTY.md](THIRD_PARTY.md) and [NOTICES.txt](NOTICES.txt) with redistributions.

## Device authorization

Create one `auth.NewDeviceFlow(store.IssueDevice)` per server and mount its `StartHandler(origin)` and `TokenHandler` on POST routes at `/oauth/device` and `/oauth/token`. The browser must authenticate the user and check the request origin before calling `ApproveDevice` or `DenyDevice`. Compare the displayed code with the CLI before approving. Use HTTPS in production.

The in-memory queue holds up to 4,096 grants for five minutes. Route each grant to the same process until exchange. A restart discards pending requests. The SQL issuer stores a namespaced SHA-256 digest in the existing sessions table for 30 days. Resolve Bearer credentials with `store.DeviceSubject(ctx, auth.BearerToken(r))` and revoke with `store.RevokeDevice(ctx, token)`. Keep browser-only routes separate. Applications with an existing session scheme can supply their own issuer.

For Cobra clients, pass the options returned by `cli.MountDeviceAuth(root, cli.DeviceAuthOptions{AppName: "my-app"})` to `cli.MountOpenAPI`. Use `login --start --json` for a nonblocking verification link and `login --wait` to resume. The provider also attempts a single exchange on an API request when a grant is pending and there is no usable token.
