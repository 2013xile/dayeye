# Dayeye Core

Five independent Go packages for business applications and CLIs. Use Go 1.27.5 or newer. The module has no workspace or local replacement requirements. Once a version is available, add the imports you use and run `go mod tidy`, or get a package directly.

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
    File: "app.toml", EnvFile: ".env", Prefix: "DAYEYE_",
})
```

Pass a defaults struct. The optional TOML or YAML file overrides defaults. The optional dotenv file overrides file values, and the process environment wins. Neither file changes the process environment. Missing files are ignored by default. Strict mode requires an explicitly specified config file and rejects unknown keys. Overrides take precedence over environment variables. Normalize can convert individual values before decoding. Parsing, conversion and `Validate() error` failures are returned. Use lower-case file keys and `koanf` tags for custom names. The example accepts `DAYEYE_ADDR`, `DAYEYE_DATA_DIR` and `DAYEYE_DB_PORT`.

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

SQLite file databases use WAL and a five-second busy timeout. New parent directories use mode 0700. Call `db.Snapshot(ctx, sourcePath, newPath)` to copy a live database, including committed WAL changes, into a new private file.

The session store supports SQLite, PostgreSQL and MySQL. It creates the sessions table and expiry index and rejects expired sessions immediately. Run `store.RunCleanup(ctx, 5*time.Minute)` in an application-owned goroutine. Handle errors and cancel the context before closing the pool. Mount `sessions.LoadAndSave` on the relevant routes. Keep cookie and token hashing settings consistent across restarts.

Use `auth.HashPassword` and `auth.VerifyPassword(hash, password)` for bcrypt. Check unknown accounts against `auth.DummyHash()` and always reject them. `auth.NewLimiter(attempts, window)` limits each key in memory. Pass authenticated principals via `WithActor` and `Actor[T]`. An OAuth2 or OIDC adapter can implement `IdentityProvider` and return a verified issuer and subject without coupling the application to a particular SDK.

## Federated sign-in and mail

Use unprefixed provider settings in application code. Read `GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET`, `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `OIDC_ISSUER`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET` and `OIDC_NAME` as needed. Construct an `auth.OAuthConfig` with the client ID, secret and exact callback URL. Pass it to `NewGitHubProvider`, `NewGoogleProvider` or `NewOIDCProvider(ctx, trustedIssuer, cfg)`. Discovery runs at startup. Use an issuer with signed ID tokens and verified email claims. Set the optional HTTP client for custom transport or testing.

Create one long-lived `auth.SSO{Providers: providers, Secure: true}` per application. Set Secure to false only for local HTTP. Call `Start(w, r, name, next)` on the login route and `Callback(w, r, name)` on the registered callback. Check the error before using the identity or issuing a session. Store a unique issuer and subject pair. Never use an email match to link accounts. An application may further restrict the local return path. Pending PKCE, state and nonce challenges live in memory for five minutes by default. Route callbacks to the same process.

For mail, pass `RESEND_API_KEY` or `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS` and the sender `MAIL_FROM` from application configuration. For email verification and recovery, select `NewResendMailer(key, from)`, `NewSMTPMailer(SMTPConfig{...})` or `NewFileMailer(path)` and call `Send(ctx, Message{To: address, Subject: subject, Text: link})`. SMTP uses implicit TLS on port 465 and STARTTLS elsewhere. Use a private directory for the 0600 development sink. Applications own one-time token storage and expiry.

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

Register Huma handlers on the returned API. Its default contract is available at `/openapi.json`. Cross-origin protection uses the standard library. Reserve `BypassPatterns` for routes that independently authenticate bearer credentials and ignore cookies. Supply a filesystem rooted at the build output with `index.html` and fingerprinted files under `assets/`. Missing API routes and assets return 404.

Set `DAYEYE_ADDR` for TCP (default `127.0.0.1:8080`) or `DAYEYE_SOCKET` for a Unix socket in a private directory. A socket takes precedence. The matching `Config` fields override the environment. Context cancellation, SIGINT and SIGTERM allow active requests to finish within the shutdown timeout, ten seconds by default.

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
