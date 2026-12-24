package server

import (
	"crypto/rand"
	"go.laravel.com/db"
	"golang.org/x/crypto/bcrypt"
	"net"
	"net/http"
	"net/mail"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type credentials struct{ DisplayName, Email, Password, AppName string }
type User struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	TeamID      string `json:"teamId"`
}

const userFields = "id,display_name,email,role,team_id"

func (a *app) setup(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if r.Method == "GET" {
		name, e := a.d.SelectOne[string](ctx, "SELECT app_name FROM settings")
		if e != nil && !db.IsNotFound(e) {
			fail(w, 500)
			return
		}
		send(w, 200, map[string]any{"needsSetup": e != nil, "appName": name, "cloudURL": os.Getenv("APP_CLOUD_URL"), "appID": os.Getenv("APP_CLOUD_ID"), "demo": a.demo})
		return
	}
	var p credentials
	if !decode(w, r, &p) {
		return
	}
	p.Email = strings.ToLower(strings.TrimSpace(p.Email))
	p.DisplayName = strings.TrimSpace(p.DisplayName)
	p.AppName = strings.TrimSpace(p.AppName)
	if p.AppName == "" {
		p.AppName = "Dayeye"
	}
	address, e := mail.ParseAddress(p.Email)
	if e != nil || address.Address != p.Email || len(p.Email) > 254 {
		fail(w, 422, "email")
		return
	}
	if p.DisplayName == "" || utf8.RuneCountInString(p.DisplayName) > 80 {
		fail(w, 422, "displayName")
		return
	}
	if utf8.RuneCountInString(p.AppName) > 80 {
		fail(w, 422, "appName")
		return
	}
	if utf8.RuneCountInString(p.Password) < 8 || len(p.Password) > 72 {
		fail(w, 422, "password")
		return
	}
	hash, e := bcrypt.GenerateFromPassword([]byte(p.Password), bcrypt.DefaultCost)
	if e != nil {
		fail(w, 500)
		return
	}
	tx, e := a.d.Begin(ctx)
	if e != nil {
		fail(w, 500)
		return
	}
	defer tx.Rollback(ctx)
	// The singleton is the setup claim. Only the winning transaction can add a user.
	_, e = tx.Exec(ctx, "INSERT INTO settings VALUES(1,?)", p.AppName)
	if db.IsUniqueViolation(e) {
		fail(w, 409)
		return
	}
	if e == nil {
		_, e = tx.Exec(ctx, "INSERT INTO users(id,display_name,email,password_hash,role) VALUES(?,?,?,?,'admin')", rand.Text(), p.DisplayName, p.Email, string(hash))
	}
	if e != nil || tx.Commit(ctx) != nil {
		fail(w, 500)
		return
	}
	send(w, 201, map[string]bool{"needsSetup": false})
}

type throttle struct {
	sync.Mutex
	until time.Time
	hits  map[string]int
}

func (l *throttle) allow(r *http.Request) bool {
	l.Lock()
	defer l.Unlock()
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	if time.Now().After(l.until) {
		l.until = time.Now().Add(time.Minute)
		l.hits = map[string]int{}
	}
	l.hits[host]++
	return l.hits[host] <= 12
}
func (a *app) login(w http.ResponseWriter, r *http.Request) {
	if !a.limit.allow(r) {
		fail(w, 429)
		return
	}
	ctx := r.Context()
	var p credentials
	if !decode(w, r, &p) {
		return
	}
	email := strings.ToLower(strings.TrimSpace(p.Email))
	row, e := a.d.SelectOne[struct{ ID, PasswordHash string }](ctx, "SELECT id,password_hash FROM users WHERE email=?", email)
	id, hash := row.ID, row.PasswordHash
	if e != nil {
		hash = a.dummy
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(p.Password)) != nil || e != nil {
		fail(w, 401)
		return
	}
	a.signIn(w, r, id)
}
func (a *app) signIn(w http.ResponseWriter, r *http.Request, id string) {
	ctx := r.Context()
	if a.sessions.RenewToken(ctx) != nil {
		fail(w, 500)
		return
	}
	a.sessions.Put(ctx, "user", id)
	a.me(w, r)
}
func (a *app) actor(w http.ResponseWriter, r *http.Request) (User, bool) {
	ctx := r.Context()
	id := a.sessions.GetString(ctx, "user")
	if id == "" {
		fail(w, 401)
		return User{}, false
	}
	user, e := a.d.SelectOne[User](ctx, "SELECT "+userFields+" FROM users WHERE id=?", id)
	if e != nil {
		if db.IsNotFound(e) {
			fail(w, 401)
		} else {
			fail(w, 500)
		}
	}
	return user, e == nil
}
func (a *app) me(w http.ResponseWriter, r *http.Request) {
	if u, ok := a.actor(w, r); ok {
		send(w, 200, u)
	}
}
func (a *app) logout(w http.ResponseWriter, r *http.Request) {
	if a.sessions.Destroy(r.Context()) != nil {
		fail(w, 500)
		return
	}
	w.WriteHeader(204)
}
