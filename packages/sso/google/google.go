// Package google configures Google sign-in using OpenID Connect.
package google

import (
	"github.com/2013xile/dayeye/packages/sso"
	"github.com/2013xile/dayeye/packages/sso/oidc"
	oidcapi "github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const Issuer = "https://accounts.google.com"

// New uses Google's static endpoints. It returns nil if ClientID is empty.
func New(c sso.OAuthConfig) *oidc.Provider {
	p, err := oidc.NewStatic(oidcapi.ProviderConfig{
		IssuerURL:   Issuer,
		AuthURL:     Issuer + "/o/oauth2/v2/auth",
		TokenURL:    "https://oauth2.googleapis.com/token",
		UserInfoURL: "https://openidconnect.googleapis.com/v1/userinfo",
		JWKSURL:     "https://www.googleapis.com/oauth2/v3/certs",
	}, c, oauth2.AuthStyleInParams)
	if err != nil {
		return nil
	}
	return p
}
