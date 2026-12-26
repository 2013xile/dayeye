// Package oidc verifies signed OpenID Connect identities.
package oidc

import (
	"context"
	"net"
	"net/url"
	"slices"
	"strings"

	"github.com/2013xile/dayeye/packages/sso"
	"github.com/2013xile/dayeye/packages/sso/internal/oauth"
	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const GoogleIssuer = "https://accounts.google.com"

type Config = sso.OAuthConfig

type Provider struct {
	client    *oauth.Client
	issuer    string
	verifier  *oidc.IDTokenVerifier
	discovery *oidc.Provider
}

func secureEndpoint(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Hostname() != "" && u.User == nil && u.Fragment == "" && (u.Scheme == "https" || u.Scheme == "http" && net.ParseIP(u.Hostname()).IsLoopback())
}

// New discovers a trusted issuer once at startup. HTTP is limited to loopback.
func New(ctx context.Context, issuer string, c Config) (*Provider, error) {
	if !secureEndpoint(issuer) || strings.Contains(issuer, "?") || c.ClientID == "" {
		return nil, sso.ErrIdentity
	}
	client := oauth.New(c, "openid", "email")
	d, err := oidc.NewProvider(oidc.ClientContext(ctx, client.HTTP), issuer)
	if err != nil {
		return nil, err
	}
	var metadata oidc.ProviderConfig
	if d.Claims(&metadata) != nil || !secureEndpoint(metadata.JWKSURL) || !secureEndpoint(metadata.AuthURL) || !secureEndpoint(metadata.TokenURL) || metadata.UserInfoURL != "" && !secureEndpoint(metadata.UserInfoURL) {
		return nil, sso.ErrIdentity
	}
	return newProvider(issuer, client, d), nil
}

// NewGoogle uses static metadata to avoid network discovery at startup.
func NewGoogle(c Config) *Provider {
	metadata := oidc.ProviderConfig{
		IssuerURL:   GoogleIssuer,
		AuthURL:     GoogleIssuer + "/o/oauth2/v2/auth",
		TokenURL:    "https://oauth2.googleapis.com/token",
		UserInfoURL: "https://openidconnect.googleapis.com/v1/userinfo",
		JWKSURL:     "https://www.googleapis.com/oauth2/v3/certs",
	}
	client := oauth.New(c, "openid", "email")
	d := metadata.NewProvider(oidc.ClientContext(context.Background(), client.HTTP))
	p := newProvider(GoogleIssuer, client, d)
	client.Config.Endpoint.AuthStyle = oauth2.AuthStyleInParams
	return p
}

func newProvider(issuer string, client *oauth.Client, d *oidc.Provider) *Provider {
	client.Config.Endpoint = d.Endpoint()
	if !slices.Contains(client.Config.Scopes, "openid") {
		client.Config.Scopes = append([]string{"openid"}, client.Config.Scopes...)
	}
	// JWKS refreshes must outlive the caller's discovery timeout.
	verifier := d.VerifierContext(oidc.ClientContext(context.Background(), client.HTTP), &oidc.Config{ClientID: client.Config.ClientID})
	return &Provider{client, issuer, verifier, d}
}

func (p *Provider) AuthorizationURL(state, nonce, challenge string) string {
	return p.client.URL(state, challenge, oidc.Nonce(nonce))
}

func (p *Provider) Exchange(ctx context.Context, code, nonce, verifier string) (sso.Identity, error) {
	if nonce == "" {
		return sso.Identity{}, sso.ErrIdentity
	}
	token, err := p.client.Token(ctx, code, verifier)
	if err != nil {
		return sso.Identity{}, err
	}
	var claims struct {
		Email           string
		Verified        bool   `json:"email_verified"`
		AuthorizedParty string `json:"azp"`
	}
	raw, _ := token.Extra("id_token").(string)
	id, err := p.verifier.Verify(ctx, raw)
	if err != nil || id.Nonce != nonce || id.Subject == "" || id.Claims(&claims) != nil {
		return sso.Identity{}, sso.ErrIdentity
	}
	if (len(id.Audience) > 1 || claims.AuthorizedParty != "") && claims.AuthorizedParty != p.client.Config.ClientID {
		return sso.Identity{}, sso.ErrIdentity
	}
	if id.AccessTokenHash != "" && id.VerifyAccessToken(token.AccessToken) != nil {
		return sso.Identity{}, sso.ErrIdentity
	}
	if claims.Email == "" && p.discovery.UserInfoEndpoint() != "" {
		info, err := p.discovery.UserInfo(oidc.ClientContext(ctx, p.client.HTTP), oauth2.StaticTokenSource(token))
		if err != nil || info.Subject != id.Subject {
			return sso.Identity{}, sso.ErrIdentity
		}
		claims.Email, claims.Verified = info.Email, info.EmailVerified
	}
	if !claims.Verified || claims.Email == "" {
		return sso.Identity{}, sso.ErrIdentity
	}
	return sso.Identity{Issuer: p.issuer, Subject: id.Subject, Email: claims.Email, EmailVerified: true}, nil
}
