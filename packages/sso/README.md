# Dayeye SSO

Use Go 1.27.5 or newer. Run `go get github.com/2013xile/dayeye/packages/sso@v0.1.0` in your application. Before publication use the matching Eye release proxy. Import the root package and only the provider subpackages you need. GitHub-only builds omit OIDC and JOSE.

## Configure providers

Register an exact callback URL for each provider. Load client IDs and secrets from protected settings. Use a trusted HTTPS issuer for discovery. Loopback HTTP is supported for local development.

```go
githubCfg := github.Config{ClientID: githubID, ClientSecret: githubSecret, RedirectURL: origin + "/oauth/github/callback"}
googleCfg := sso.OAuthConfig{ClientID: googleID, ClientSecret: googleSecret, RedirectURL: origin + "/oauth/google/callback"}
manager := &sso.Manager{
    Secure: true,
    Providers: map[string]sso.Provider{
        "github": github.New(githubCfg),
        "google": google.New(googleCfg),
    },
}
```

Import `github.com/2013xile/dayeye/packages/sso/github` for GitHub and `github.com/2013xile/dayeye/packages/sso/google` for Google. Register Google only when the client ID is configured. Both configs accept an optional HTTPClient and Scopes. GitHub defaults to `read:user user:email` and requires a verified primary address. OIDC defaults to `openid email` and always includes `openid`. Custom scopes replace the defaults.

For other OpenID Connect providers, import `github.com/2013xile/dayeye/packages/sso/oidc`. For discovery, use `provider, err := oidc.New(ctx, issuer, cfg)` and handle startup errors before registering the provider. For trusted static metadata, pass a `ProviderConfig` from `github.com/coreos/go-oidc/v3/oidc` to `oidc.NewStatic(metadata, cfg, authStyle)`. Supply the issuer, authorization, token and JWKS URLs. UserInfo is optional. Both constructors verify ID tokens. `google.New` uses static metadata. Use `google.Issuer` for Google discovery. The discovery context may be canceled after construction. Keep the HTTP client available for key rotation. Configure issuers such as Okta, Keycloak, Auth0 or tenant-specific Microsoft Entra ID to provide a signed ID token with a nonce and a verified email in the token or matching UserInfo response. Check the issuer's claim and scope support before enabling it.

## Handle sign-in

Share a manager across requests. Use Secure for HTTPS to set a host-only `__Host-` state cookie. Use a separate cookie name for each application on a host. Wire GET routes for `/oauth/{provider}/start` and `/oauth/{provider}/callback`.

1. Call `manager.Start(w, r, name, next)` and handle errors. SafeNext restricts redirects to local paths. The manager generates state, browser binding, nonce and a PKCE S256 challenge.
2. Call `id, next, err := manager.Callback(w, r, name)`. Reject errors and enforce local enrollment and email verification rules before creating a session. Bind the issuer and subject together. Never merge accounts by email alone.
3. For Dayeye storage, append `sso.Migration()` after creating users. It uses migration name `004_identities`. Alternatively use `sso.IdentitiesTable` in your own migration. Store the issuer in provider, the subject in subject and the local 64-character user key in user_id. Reject email collisions transactionally and keep administrator setup separate.

Pending logins expire after five minutes by default. The built-in MemoryFlowStore holds at most 10,000 states per manager. Route callbacks to that process or supply a shared FlowStore in Flows. Keep state private and consume it atomically. To support another provider, implement sso.Provider in a new subpackage and register it in the application.

Run `GOWORK=off CGO_ENABLED=0 go test ./...` and `GOWORK=off go test -race ./...`. Distribute [LICENSE](LICENSE), [THIRD_PARTY.md](THIRD_PARTY.md) and [NOTICES.txt](NOTICES.txt) with the software.
