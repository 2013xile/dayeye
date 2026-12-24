package server

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"example.com/dayeye-app/database/migrations"
	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"go.laravel.com/db"
	"golang.org/x/crypto/bcrypt"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

type app struct {
	d        *db.DB
	sessions *scs.SessionManager
	limit    throttle
	dummy    string
	now      func() time.Time
	demo     bool
}

func send(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
func fail(w http.ResponseWriter, status int, fields ...string) {
	m := map[string]string{}
	for _, k := range fields {
		m[k] = "invalid"
	}
	send(w, status, map[string]any{"code": strings.ToUpper(strings.ReplaceAll(http.StatusText(status), " ", "_")), "message": http.StatusText(status), "requestId": rand.Text(), "fieldErrors": m})
}
func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32768))
	if dec.Decode(dst) != nil || dec.Decode(new(any)) != io.EOF {
		fail(w, 422)
		return false
	}
	return true
}
func New(d *db.DB, origin string, web fs.FS, now func() time.Time, demo ...bool) (http.Handler, error) {
	if _, err := (db.Migrator{DB: d, Migrations: migrations.All}).Migrate(context.Background()); err != nil {
		return nil, err
	}
	s := scs.New()
	s.HashTokenInStore = true
	s.Cookie.Secure = strings.HasPrefix(origin, "https://")
	dummy, err := bcrypt.GenerateFromPassword([]byte(rand.Text()), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	a := &app{d: d, sessions: s, dummy: string(dummy), now: now}
	if len(demo) > 0 && demo[0] {
		if err := a.seed(context.Background()); err != nil {
			return nil, err
		}
	}
	mux := chi.NewRouter()
	mux.Route("/api", func(api chi.Router) {
		api.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Cache-Control", "no-store")
				if r.Method != "GET" && r.Method != "HEAD" && (r.Header.Get("Origin") == "" || r.Header.Get("Origin") != origin && !(origin == "http://127.0.0.1:8080" && r.Header.Get("Origin") == "http://127.0.0.1:5173")) {
					fail(w, 403)
					return
				}
				next.ServeHTTP(w, r)
			})
		}, s.LoadAndSave)
		api.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			if d.Pool().PingContext(r.Context()) != nil {
				fail(w, 503)
				return
			}
			send(w, 200, map[string]bool{"ready": true})
		})
		api.Get("/setup", a.setup)
		api.Post("/setup", a.setup)
		api.Post("/session", a.login)
		api.Delete("/session", a.logout)
		api.Get("/me", a.me)
		api.Get("/customers", a.customers)
		api.Post("/customers", a.createCustomer)
		api.Get("/customers/{id}", a.details)
		api.Get("/customers/{id}/follow-ups", a.details)
		api.Post("/customers/{id}/follow-ups", a.follow)
		if a.demo {
			api.Post("/demo/{role}", a.demoLogin)
		}
		api.NotFound(func(w http.ResponseWriter, r *http.Request) { fail(w, 404) })
	})
	mux.NotFound(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/")
		if web != nil && r.Method == "GET" && fs.ValidPath(p) && strings.HasPrefix(p, "assets/") && path.Ext(p) != "" {
			http.ServeFileFS(w, r, web, p)
			return
		}
		if web != nil && r.Method == "GET" && !strings.HasPrefix(p, "assets/") && path.Ext(p) == "" && strings.Contains(r.Header.Get("Accept"), "text/html") {
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFileFS(w, r, web, "index.html")
			return
		}
		http.NotFound(w, r)
	})
	return mux, nil
}
