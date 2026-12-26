package server

import (
	"context"
	"crypto/rand"
	"net/http"
	"net/mail"
	"strings"

	"github.com/2013xile/dayeye/core/auth"
	"github.com/go-chi/chi/v5"
	"go.laravel.com/db"
)

type Provider struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type SignIn struct {
	providers []Provider
	flow      auth.SSO
}

func NewSignIn(origin string) *SignIn {
	return &SignIn{flow: auth.SSO{Secure: strings.HasPrefix(origin, "https://"), CookieName: "app_oauth", Providers: make(map[string]auth.IdentityProvider)}}
}

func (s *SignIn) Add(id, name string, p auth.IdentityProvider) {
	s.providers = append(s.providers, Provider{id, name})
	s.flow.Providers[id] = p
}

func (a *app) oauth(r chi.Router) {
	r.Get("/oauth/{provider}/start", func(w http.ResponseWriter, r *http.Request) {
		name := chi.URLParam(r, "provider")
		if a.sso.flow.Start(w, r, name, r.URL.Query().Get("next")) != nil {
			fail(w, 404)
		}
	})
	r.Get("/oauth/{provider}/callback", func(w http.ResponseWriter, r *http.Request) {
		name := chi.URLParam(r, "provider")
		id, next, err := a.sso.flow.Callback(w, r, name)
		if err != nil || !id.EmailVerified {
			fail(w, 403)
			return
		}
		// A different configured issuer must never inherit an old issuer's accounts.
		if name == "oidc" {
			name += ":" + id.Issuer
		}
		user, err := a.federatedUser(r.Context(), name, id)
		if err != nil {
			fail(w, 403)
			return
		}
		if _, err = a.signIn(r.Context(), user); err != nil {
			fail(w, 500)
			return
		}
		http.Redirect(w, r, next, http.StatusSeeOther)
	})
}

func (a *app) federatedUser(ctx context.Context, provider string, id auth.Identity) (string, error) {
	email := strings.ToLower(strings.TrimSpace(id.Email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 254 || len(provider) > 384 || len(id.Subject) > 255 || strings.TrimSpace(id.Subject) != id.Subject {
		return "", auth.ErrIdentity
	}
	tx, err := a.d.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	// Only password setup can claim the first administrator.
	if _, err = tx.SelectOne[int](ctx, "SELECT singleton FROM settings WHERE singleton=1"); err != nil {
		return "", err
	}
	user, err := tx.SelectOne[string](ctx, "SELECT user_id FROM user_identities WHERE provider=? AND subject=?", provider, id.Subject)
	if db.IsNotFound(err) {
		user = rand.Text()
		// A unique email collision rolls back the whole registration.
		_, err = tx.Exec(ctx, "INSERT INTO users(id,display_name,email,password_hash,role) VALUES(?,?,?,'!','member')", user, email, email)
		if err == nil {
			_, err = tx.Exec(ctx, "INSERT INTO user_identities(provider,subject,user_id) VALUES(?,?,?)", provider, id.Subject, user)
		}
	}
	if err != nil {
		return "", err
	}
	return user, tx.Commit(ctx)
}
