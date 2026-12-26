package server

import (
	"context"
	"crypto/rand"
	"github.com/2013xile/dayeye/core/auth"
	"github.com/danielgtaylor/huma/v2"
	"go.laravel.com/db"
	"net"
	"net/mail"
	"os"
	"strings"
	"unicode/utf8"
)

type Credentials struct {
	DisplayName string `json:"displayName,omitempty"`
	Email       string `json:"email"`
	Password    string `json:"password" writeOnly:"true"`
	AppName     string `json:"appName,omitempty"`
}
type User struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	TeamID      string `json:"teamId"`
}

const userFields = "id,display_name,email,role,team_id"

type SetupStatus struct {
	Providers  []Provider `json:"providers,omitempty"`
	Demo       bool       `json:"demo"`
	NeedsSetup bool       `json:"needsSetup"`
	AppName    string     `json:"appName"`
	CloudURL   string     `json:"cloudURL"`
	AppID      string     `json:"appID"`
}

func (a *app) status(ctx context.Context, _ *empty) (*response[SetupStatus], error) {
	name, e := a.d.SelectOne[string](ctx, "SELECT app_name FROM settings")
	if e != nil && !db.IsNotFound(e) {
		return nil, failure(500)
	}
	return ok(SetupStatus{a.sso.providers, a.demo, e != nil, name, os.Getenv("DAYEYE_CLOUD_URL"), os.Getenv("DAYEYE_CLOUD_ID")})
}

type setupInput struct{ Body Credentials }

func (a *app) setup(ctx context.Context, in *setupInput) (*response[map[string]bool], error) {
	p := in.Body
	p.Email = strings.ToLower(strings.TrimSpace(p.Email))
	p.DisplayName = strings.TrimSpace(p.DisplayName)
	p.AppName = strings.TrimSpace(p.AppName)
	if p.AppName == "" {
		p.AppName = "Dayeye"
	}
	address, e := mail.ParseAddress(p.Email)
	if e != nil || address.Address != p.Email || len(p.Email) > 254 {
		return nil, failure(422, "email")
	}
	if p.DisplayName == "" || utf8.RuneCountInString(p.DisplayName) > 80 {
		return nil, failure(422, "displayName")
	}
	if utf8.RuneCountInString(p.AppName) > 80 {
		return nil, failure(422, "appName")
	}
	if utf8.RuneCountInString(p.Password) < 8 || len(p.Password) > 72 {
		return nil, failure(422, "password")
	}
	hash, e := auth.HashPassword(p.Password)
	if e != nil {
		return nil, failure(500)
	}
	tx, e := a.d.Begin(ctx)
	if e != nil {
		return nil, failure(500)
	}
	defer tx.Rollback(ctx)
	// The singleton is the setup claim. Only the winner can add a user.
	_, e = tx.Exec(ctx, "INSERT INTO settings VALUES(1,?)", p.AppName)
	if db.IsUniqueViolation(e) {
		return nil, failure(409)
	}
	if e == nil {
		_, e = tx.Exec(ctx, "INSERT INTO users(id,display_name,email,password_hash,role) VALUES(?,?,?,?,'admin')", rand.Text(), p.DisplayName, p.Email, hash)
	}
	if e != nil || tx.Commit(ctx) != nil {
		return nil, failure(500)
	}
	return ok(map[string]bool{"needsSetup": false})
}

type loginInput struct {
	Body Credentials
	host string
}

func (in *loginInput) Resolve(ctx huma.Context) []error {
	in.host, _, _ = net.SplitHostPort(ctx.RemoteAddr())
	return nil
}
func (a *app) login(ctx context.Context, in *loginInput) (*response[User], error) {
	if !a.limit.Allow(in.host) {
		return nil, failure(429)
	}
	email := strings.ToLower(strings.TrimSpace(in.Body.Email))
	row, e := a.d.SelectOne[struct{ ID, PasswordHash string }](ctx, "SELECT id,password_hash FROM users WHERE email=?", email)
	hash := row.PasswordHash
	if e != nil || hash == "!" {
		hash = auth.DummyHash()
	}
	if !auth.VerifyPassword(hash, in.Body.Password) || e != nil || row.PasswordHash == "!" {
		return nil, failure(401)
	}
	return a.signIn(ctx, row.ID)
}
func (a *app) signIn(ctx context.Context, id string) (*response[User], error) {
	if a.sessions.RenewToken(ctx) != nil {
		return nil, failure(500)
	}
	a.sessions.Put(ctx, "user", id)
	return a.me(ctx, nil)
}
func (a *app) actor(ctx context.Context) (User, error) {
	id := a.sessions.GetString(ctx, "user")
	if id == "" {
		return User{}, failure(401)
	}
	u, e := a.d.SelectOne[User](ctx, "SELECT "+userFields+" FROM users WHERE id=?", id)
	if db.IsNotFound(e) {
		return User{}, failure(401)
	}
	if e != nil {
		return User{}, failure(500)
	}
	return u, nil
}
func (a *app) me(ctx context.Context, _ *empty) (*response[User], error) {
	u, err := a.actor(ctx)
	if err != nil {
		return nil, err
	}
	return ok(u)
}
func (a *app) logout(ctx context.Context, _ *empty) (*empty, error) {
	if a.sessions.Destroy(ctx) != nil {
		return nil, failure(500)
	}
	return nil, nil
}
