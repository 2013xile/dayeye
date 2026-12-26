// Package oauth shares the authorization code and PKCE plumbing.
package oauth

import (
	"context"
	"net/http"
	"slices"
	"time"

	"github.com/2013xile/dayeye/packages/sso"
	"golang.org/x/oauth2"
)

type Client struct {
	Config oauth2.Config
	HTTP   *http.Client
}

func New(c sso.OAuthConfig, defaults ...string) *Client {
	client := c.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	if len(c.Scopes) != 0 {
		defaults = slices.Clone(c.Scopes)
	}
	return &Client{HTTP: client, Config: oauth2.Config{ClientID: c.ClientID, ClientSecret: c.ClientSecret, RedirectURL: c.RedirectURL, Scopes: defaults}}
}

func (c *Client) URL(state, challenge string, opts ...oauth2.AuthCodeOption) string {
	opts = append(opts, oauth2.SetAuthURLParam("code_challenge_method", "S256"), oauth2.SetAuthURLParam("code_challenge", challenge))
	return c.Config.AuthCodeURL(state, opts...)
}

func (c *Client) Token(ctx context.Context, code, verifier string) (*oauth2.Token, error) {
	if code == "" || verifier == "" || c.Config.ClientID == "" {
		return nil, sso.ErrIdentity
	}
	ctx = context.WithValue(ctx, oauth2.HTTPClient, c.HTTP)
	token, err := c.Config.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return nil, sso.ErrIdentity
	}
	return token, nil
}
