package auth

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

type OAuthConfig struct {
	ClientID, ClientSecret, RedirectURL string
	HTTPClient                          *http.Client
}

type provider struct {
	config    oauth2.Config
	client    *http.Client
	issuer    string
	verifier  *oidc.IDTokenVerifier
	discovery *oidc.Provider
}

func newProvider(c OAuthConfig, issuer string, ep oauth2.Endpoint, scopes ...string) *provider {
	client := c.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	return &provider{config: oauth2.Config{ClientID: c.ClientID, ClientSecret: c.ClientSecret, RedirectURL: c.RedirectURL, Endpoint: ep, Scopes: scopes}, issuer: issuer, client: client}
}

const githubIssuer = "https://github.com"
const googleIssuer = "https://accounts.google.com"

func NewGitHubProvider(c OAuthConfig) IdentityProvider {
	return newProvider(c, githubIssuer, oauth2.Endpoint{AuthURL: githubIssuer + "/login/oauth/authorize", TokenURL: githubIssuer + "/login/oauth/access_token", AuthStyle: oauth2.AuthStyleInParams}, "read:user", "user:email")
}

func NewGoogleProvider(c OAuthConfig) IdentityProvider {
	p := newProvider(c, googleIssuer, oauth2.Endpoint{AuthURL: googleIssuer + "/o/oauth2/v2/auth", TokenURL: "https://oauth2.googleapis.com/token", AuthStyle: oauth2.AuthStyleInParams}, "openid", "email")
	keys := oidc.NewRemoteKeySet(oidc.ClientContext(context.Background(), p.client), "https://www.googleapis.com/oauth2/v3/certs")
	p.verifier = oidc.NewVerifier(googleIssuer, keys, &oidc.Config{ClientID: c.ClientID})
	return p
}

func secureEndpoint(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Hostname() != "" && u.User == nil && u.Fragment == "" && (u.Scheme == "https" || u.Scheme == "http" && net.ParseIP(u.Hostname()).IsLoopback())
}

// NewOIDCProvider discovers a trusted issuer once at startup. The only
// exception to HTTPS is a loopback address for local development.
func NewOIDCProvider(ctx context.Context, issuer string, c OAuthConfig) (IdentityProvider, error) {
	if !secureEndpoint(issuer) || strings.Contains(issuer, "?") || c.ClientID == "" {
		return nil, ErrIdentity
	}
	p := newProvider(c, issuer, oauth2.Endpoint{}, "openid", "email")
	ctx = oidc.ClientContext(ctx, p.client)
	d, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, err
	}
	p.discovery = d
	p.config.Endpoint = d.Endpoint()
	var metadata struct {
		Keys     string `json:"jwks_uri"`
		UserInfo string `json:"userinfo_endpoint"`
	}
	if d.Claims(&metadata) != nil || !secureEndpoint(metadata.Keys) || !secureEndpoint(p.config.Endpoint.AuthURL) || !secureEndpoint(p.config.Endpoint.TokenURL) || metadata.UserInfo != "" && !secureEndpoint(metadata.UserInfo) {
		return nil, ErrIdentity
	}
	p.verifier = d.VerifierContext(ctx, &oidc.Config{ClientID: c.ClientID})
	return p, nil
}

func (p *provider) AuthorizationURL(state, nonce, challenge string) string {
	opts := []oauth2.AuthCodeOption{oauth2.SetAuthURLParam("code_challenge_method", "S256"), oauth2.SetAuthURLParam("code_challenge", challenge)}
	if p.verifier != nil {
		opts = append(opts, oidc.Nonce(nonce))
	}
	return p.config.AuthCodeURL(state, opts...)
}

func (p *provider) Exchange(ctx context.Context, code, nonce, verifier string) (Identity, error) {
	if verifier == "" || code == "" {
		return Identity{}, ErrIdentity
	}
	ctx = oidc.ClientContext(ctx, p.client)
	token, err := p.config.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return Identity{}, ErrIdentity
	}
	if p.verifier == nil {
		return p.github(ctx, token)
	}
	var claims struct {
		Sub, Email      string
		Verified        bool   `json:"email_verified"`
		AuthorizedParty string `json:"azp"`
	}
	raw, _ := token.Extra("id_token").(string)
	if raw == "" && p.discovery == nil {
		// Google OAuth2 also supports a bearer-authenticated UserInfo response.
		if p.read(ctx, token, "https://openidconnect.googleapis.com/v1/userinfo", &claims) != nil {
			return Identity{}, ErrIdentity
		}
	} else {
		id, err := p.verifier.Verify(ctx, raw)
		if err != nil || nonce == "" || id.Nonce != nonce || id.Subject == "" || id.Claims(&claims) != nil {
			return Identity{}, ErrIdentity
		}
		if (len(id.Audience) > 1 || claims.AuthorizedParty != "") && claims.AuthorizedParty != p.config.ClientID {
			return Identity{}, ErrIdentity
		}
		if id.AccessTokenHash != "" && id.VerifyAccessToken(token.AccessToken) != nil {
			return Identity{}, ErrIdentity
		}
		if claims.Email == "" && p.discovery != nil {
			info, err := p.discovery.UserInfo(ctx, oauth2.StaticTokenSource(token))
			if err != nil || info.Subject != id.Subject {
				return Identity{}, ErrIdentity
			}
			claims.Email, claims.Verified = info.Email, info.EmailVerified
		}
	}
	if claims.Sub == "" || !claims.Verified || claims.Email == "" {
		return Identity{}, ErrIdentity
	}
	return Identity{Issuer: p.issuer, Subject: claims.Sub, Email: claims.Email, EmailVerified: true}, nil
}

func (p *provider) read(ctx context.Context, t *oauth2.Token, endpoint string, v any) error {
	req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	if err != nil {
		return err
	}
	t.SetAuthHeader(req)
	res, err := p.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return ErrIdentity
	}
	return json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(v)
}

func (p *provider) github(ctx context.Context, t *oauth2.Token) (Identity, error) {
	var user struct{ ID int64 }
	var emails []struct {
		Email             string
		Primary, Verified bool
	}
	if p.read(ctx, t, "https://api.github.com/user", &user) == nil && user.ID > 0 && p.read(ctx, t, "https://api.github.com/user/emails", &emails) == nil {
		for _, m := range emails {
			if m.Primary && m.Verified && m.Email != "" {
				return Identity{Issuer: p.issuer, Subject: strconv.FormatInt(user.ID, 10), Email: m.Email, EmailVerified: true}, nil
			}
		}
	}
	return Identity{}, ErrIdentity
}
