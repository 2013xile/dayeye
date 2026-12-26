// Package github authenticates GitHub accounts with a verified primary email.
package github

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/2013xile/dayeye/packages/sso"
	"github.com/2013xile/dayeye/packages/sso/internal/oauth"
	"golang.org/x/oauth2"
)

type Config = sso.OAuthConfig

const issuer = "https://github.com"

type Provider struct{ client *oauth.Client }

func New(c Config) *Provider {
	client := oauth.New(c, "read:user", "user:email")
	client.Config.Endpoint = oauth2.Endpoint{AuthURL: issuer + "/login/oauth/authorize", TokenURL: issuer + "/login/oauth/access_token", AuthStyle: oauth2.AuthStyleInParams}
	return &Provider{client}
}

func (p *Provider) AuthorizationURL(state, _, challenge string) string {
	return p.client.URL(state, challenge)
}

func (p *Provider) Exchange(ctx context.Context, code, _, verifier string) (sso.Identity, error) {
	t, err := p.client.Token(ctx, code, verifier)
	if err != nil {
		return sso.Identity{}, err
	}
	var user struct{ ID int64 }
	var emails []struct {
		Email             string
		Primary, Verified bool
	}
	if p.read(ctx, t, "https://api.github.com/user", &user) == nil && user.ID > 0 && p.read(ctx, t, "https://api.github.com/user/emails", &emails) == nil {
		for _, m := range emails {
			if m.Primary && m.Verified && m.Email != "" {
				return sso.Identity{Issuer: issuer, Subject: strconv.FormatInt(user.ID, 10), Email: m.Email, EmailVerified: true}, nil
			}
		}
	}
	return sso.Identity{}, sso.ErrIdentity
}

func (p *Provider) read(ctx context.Context, t *oauth2.Token, endpoint string, v any) error {
	req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	if err != nil {
		return err
	}
	t.SetAuthHeader(req)
	res, err := p.client.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return sso.ErrIdentity
	}
	return json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(v)
}
