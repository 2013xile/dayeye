package server

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"time"

	"example.com/dayeye-crm/database/migrations"
	"github.com/2013xile/dayeye/core/auth"
	database "github.com/2013xile/dayeye/core/db"
	transport "github.com/2013xile/dayeye/core/server"
	"github.com/alexedwards/scs/v2"
	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"
	"go.laravel.com/db"
)

type Brand struct {
	Name string `koanf:"app_name"`
	Logo string `koanf:"app_logo"`
}

type app struct {
	brand    Brand
	demo     bool
	d        *db.DB
	sessions *scs.SessionManager
	limit    *auth.Limiter
	now      func() time.Time
}

type problem struct {
	status    int
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	RequestID string            `json:"requestId"`
	Fields    map[string]string `json:"fieldErrors"`
}

func (p *problem) Error() string  { return p.Message }
func (p *problem) GetStatus() int { return p.status }
func failure(status int, fields ...string) *problem {
	message := http.StatusText(status)
	p := &problem{status, strings.ToUpper(strings.ReplaceAll(message, " ", "_")), message, rand.Text(), map[string]string{}}
	for _, k := range fields {
		p.Fields[k] = "invalid"
	}
	return p
}
func fail(w http.ResponseWriter, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(failure(status))
}

func New(d *db.DB, origin string, web fs.FS, now func() time.Time, demo ...bool) (http.Handler, error) {
	return Start(context.Background(), d, origin, web, Brand{}, now, demo...)
}

func Start(ctx context.Context, d *db.DB, origin string, web fs.FS, brand Brand, now func() time.Time, demo ...bool) (http.Handler, error) {
	if err := database.Migrate(ctx, d, migrations.All); err != nil {
		return nil, err
	}
	store, err := auth.NewSessionStore(ctx, d)
	if err != nil {
		return nil, err
	}
	s := scs.New()
	s.HashTokenInStore = true
	s.Cookie.Secure = strings.HasPrefix(origin, "https://")
	s.Store = store
	brand.Name = strings.TrimSpace(brand.Name)
	if brand.Name == "" {
		brand.Name = "FarSail CRM"
	}
	brand.Logo = strings.TrimSpace(brand.Logo)
	a := &app{brand: brand, d: d, sessions: s, limit: auth.NewLimiter(12, time.Minute), now: now}
	if len(demo) > 0 && demo[0] {
		if err := a.seed(ctx); err != nil {
			return nil, err
		}
	}
	origins := []string{origin}
	if origin == "http://127.0.0.1:8080" {
		origins = append(origins, "http://127.0.0.1:5173")
	}
	r, err := transport.NewRouter(transport.RouterOptions{TrustedOrigins: origins})
	if err != nil {
		return nil, err
	}
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			if r.Method != "GET" && r.Method != "HEAD" && r.Header.Get("Origin") != origin && !(len(origins) > 1 && r.Header.Get("Origin") == origins[1]) {
				fail(w, 403)
				return
			}
			next.ServeHTTP(w, r)
		})
	}, s.LoadAndSave)
	a.api(r)
	if web != nil {
		files := http.FileServerFS(web)
		for _, path := range []string{"/favicon.svg", "/logo.svg"} {
			r.Get(path, func(w http.ResponseWriter, req *http.Request) {
				w.Header().Set("Cache-Control", "no-cache")
				files.ServeHTTP(w, req)
			})
		}
		if err := transport.MountSPA(r, web); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}
	r.HandleFunc("/api/*", func(w http.ResponseWriter, r *http.Request) { fail(w, 404) })
	if ctx.Done() != nil {
		go store.RunCleanup(ctx, 5*time.Minute)
	}
	return r, nil
}

type response[T any] struct{ Body T }

func ok[T any](body T) (*response[T], error) { return &response[T]{body}, nil }

type empty struct{}

func operation(method, path, tag, id, summary string, status int) huma.Operation {
	return huma.Operation{Method: method, Path: "/api/" + path, Tags: []string{tag}, OperationID: tag + "-" + id, Summary: summary, DefaultStatus: status, MaxBodyBytes: 32768, SkipValidateBody: true}
}

func (a *app) api(r chi.Router) huma.API {
	cfg := huma.DefaultConfig("Dayeye", "1.0.0")
	cfg.CreateHooks = nil
	api := transport.NewAPI(r, cfg)
	huma.Register(api, operation("GET", "health", "system", "health", "Check database readiness", 200), func(ctx context.Context, _ *empty) (*response[map[string]bool], error) {
		if a.d.Pool().PingContext(ctx) != nil {
			return nil, failure(503)
		}
		return ok(map[string]bool{"ready": true})
	})
	huma.Register(api, operation("GET", "setup", "setup", "status", "Read application setup status", 200), a.status)
	huma.Register(api, operation("POST", "setup", "setup", "create", "Create the first administrator", 201), a.setup)
	huma.Register(api, operation("POST", "session", "session", "login", "Sign in", 200), a.login)
	huma.Register(api, operation("DELETE", "session", "session", "logout", "Sign out", 204), a.logout)
	huma.Register(api, operation("GET", "me", "session", "me", "Read current identity", 200), a.me)
	a.registerCRM(api)
	return api
}

func OpenAPI() ([]byte, error) {
	a := &app{demo: true}
	return json.Marshal(a.api(chi.NewRouter()).OpenAPI())
}
