package server

import (
	"context"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/2013xile/dayeye/core/auth"
	"go.laravel.com/db"
)

type Credentials struct {
	DisplayName string `json:"displayName,omitempty"`
	Email       string `json:"email"`
	Password    string `json:"password" writeOnly:"true"`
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
	NeedsSetup bool   `json:"needsSetup"`
	AppName    string `json:"appName"`
	AppLogo    string `json:"appLogo,omitempty"`
}

func needsSetup(ctx context.Context, d *db.DB) (bool, error) {
	_, err := d.SelectOne[int](ctx, "SELECT 1 FROM users LIMIT 1")
	if db.IsNotFound(err) {
		return true, nil
	}
	return false, err
}

func (a *app) status(ctx context.Context, _ *empty) (*response[SetupStatus], error) {
	needed, e := needsSetup(ctx, a.d)
	if e != nil {
		return nil, failure(500)
	}
	return ok(SetupStatus{
		NeedsSetup: needed, AppName: a.public.Name, AppLogo: a.public.Logo,
	})
}

type setupInput struct{ Body Credentials }

func validPassword(password string) bool {
	return len(password) <= 72 && utf8.RuneCountInString(password) >= 8
}

func (a *app) setup(ctx context.Context, in *setupInput) (*response[map[string]bool], error) {
	p := in.Body
	p.Email = strings.ToLower(strings.TrimSpace(p.Email))
	p.DisplayName = strings.TrimSpace(p.DisplayName)
	address, e := mail.ParseAddress(p.Email)
	if e != nil || address.Address != p.Email || len(p.Email) > 254 {
		return nil, failure(422, "email")
	}
	if p.DisplayName == "" || utf8.RuneCountInString(p.DisplayName) > 80 {
		return nil, failure(422, "displayName")
	}
	if !validPassword(p.Password) {
		return nil, failure(422, "password")
	}
	needed, e := needsSetup(ctx, a.d)
	if e != nil {
		return nil, failure(500)
	}
	if !needed {
		return nil, failure(409)
	}
	hash, e := auth.HashPassword(p.Password)
	if e != nil {
		return nil, failure(500)
	}
	// Existing users close setup. The fixed primary key also arbitrates concurrent
	// first requests with different emails, even across server processes.
	_, e = a.d.Exec(ctx, `INSERT INTO users(id,display_name,email,password_hash,role)
 VALUES('first-admin',?,?,?,'admin')`, p.DisplayName, p.Email, hash)
	if db.IsUniqueViolation(e) {
		return nil, failure(409)
	}
	if e != nil {
		return nil, failure(500)
	}
	return ok(map[string]bool{"needsSetup": false})
}

type loginInput struct{ Body Credentials }

func (a *app) login(ctx context.Context, in *loginInput) (*response[User], error) {
	if _, ok := auth.Actor[deviceSession](ctx); ok {
		return nil, failure(403)
	}
	email := strings.ToLower(strings.TrimSpace(in.Body.Email))
	if !a.limit.Allow("email:" + email) {
		return nil, failure(429)
	}
	row, e := a.d.SelectOne[struct{ ID, PasswordHash string }](ctx, "SELECT id,password_hash FROM users WHERE email=?", email)
	hash := row.PasswordHash
	if e != nil || hash == "!" {
		hash = auth.DummyHash()
	}
	if !auth.VerifyPassword(hash, in.Body.Password) || e != nil || row.PasswordHash == "!" {
		return nil, coded(401, "invalid_credentials", "Invalid email or password.")
	}
	return a.signIn(ctx, row.ID)
}

type PasswordChange struct {
	CurrentPassword string `json:"currentPassword" writeOnly:"true"`
	NewPassword     string `json:"newPassword" writeOnly:"true"`
}

type passwordInput struct{ Body PasswordChange }

func (a *app) changePassword(ctx context.Context, in *passwordInput) (*empty, error) {
	if _, ok := auth.Actor[deviceSession](ctx); ok {
		return nil, failure(403)
	}
	id := a.sessions.GetString(ctx, "user")
	if id == "" {
		return nil, failure(401)
	}
	if !a.limit.Allow("password:" + id) {
		return nil, failure(429)
	}
	current, err := a.d.SelectOne[string](ctx, "SELECT password_hash FROM users WHERE id=?", id)
	if db.IsNotFound(err) {
		return nil, failure(401)
	}
	if err != nil {
		return nil, failure(500)
	}
	if !validPassword(in.Body.NewPassword) {
		return nil, failure(422, "newPassword")
	}
	if !auth.VerifyPassword(current, in.Body.CurrentPassword) {
		return nil, coded(401, "invalid_credentials", "Incorrect current password.")
	}
	hash, err := auth.HashPassword(in.Body.NewPassword)
	if err != nil {
		return nil, failure(500)
	}
	// Only replace the hash we verified, even if two changes race.
	result, err := a.d.Exec(ctx, "UPDATE users SET password_hash=? WHERE id=? AND password_hash=?", hash, id, current)
	if err != nil {
		return nil, failure(500)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return nil, failure(500)
	}
	if changed == 0 {
		return nil, coded(401, "invalid_credentials", "Incorrect current password.")
	}
	if a.sessions.RenewToken(ctx) != nil {
		return nil, failure(500)
	}
	return nil, nil
}

func (a *app) signIn(ctx context.Context, id string) (*response[User], error) {
	if a.sessions.RenewToken(ctx) != nil {
		return nil, failure(500)
	}
	a.sessions.Put(ctx, "user", id)
	return a.me(ctx, nil)
}
func (a *app) actor(ctx context.Context) (User, *problem) {
	id := a.sessions.GetString(ctx, "user")
	if device, ok := auth.Actor[deviceSession](ctx); ok {
		id = device.subject
	}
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
	if device, ok := auth.Actor[deviceSession](ctx); ok {
		if a.store.RevokeDevice(ctx, device.token) != nil {
			return nil, failure(500)
		}
		return nil, nil
	}
	if a.sessions.Destroy(ctx) != nil {
		return nil, failure(500)
	}
	return nil, nil
}
