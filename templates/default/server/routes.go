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

	"example.com/dayeye-app/database/migrations"
	"github.com/2013xile/dayeye/core/auth"
	database "github.com/2013xile/dayeye/core/db"
	"github.com/2013xile/dayeye/core/log"
	transport "github.com/2013xile/dayeye/core/server"
	"github.com/alexedwards/scs/v2"
	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"
	"go.laravel.com/db"
)

type app struct {
	public   PublicConfig
	d        *db.DB
	sessions *scs.SessionManager
	store    *auth.SQLStore
	devices  *auth.DeviceFlow
	limit    *auth.Limiter
	now      func() time.Time
}

type problem struct {
	Status    int               `json:"status"`
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	RequestID string            `json:"requestId"`
	Fields    map[string]string `json:"fieldErrors"`
}

func (p *problem) Error() string  { return p.Message }
func (p *problem) GetStatus() int { return p.Status }
func failure(status int, fields ...string) *problem {
	code, message := "internal_error", "The request could not be completed."
	switch status {
	case 400, 413, 415, 422:
		code, message = "validation_error", "Check the submitted fields."
	case 401:
		code, message = "unauthorized", "Sign in to continue."
	case 403:
		code, message = "forbidden", "Access denied."
	case 404:
		code, message = "not_found", "Resource not found."
	case 409:
		code, message = "setup_complete", "Already set up. Refresh to sign in."
	case 429:
		code, message = "too_many_attempts", "Too many attempts. Try later."
	case 503:
		code, message = "service_unavailable", "Service unavailable. Reload to retry."
	}
	p := &problem{status, code, message, "", map[string]string{}}
	for _, k := range fields {
		p.Fields[k] = "invalid"
	}
	return p
}
func coded(status int, code, message string) *problem {
	p := failure(status)
	p.Code, p.Message = code, message
	return p
}
func (p *problem) identify(ctx context.Context) *problem {
	p.RequestID = log.RequestID(ctx)
	if p.RequestID == "" {
		p.RequestID = rand.Text()
	}
	return p
}
func fail(w http.ResponseWriter, r *http.Request, status int) { writeProblem(w, r, failure(status)) }
func writeProblem(w http.ResponseWriter, r *http.Request, p *problem) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(p.Status)
	json.NewEncoder(w).Encode(p.identify(r.Context()))
}

func New(d *db.DB, origin string, web fs.FS, now func() time.Time) (http.Handler, error) {
	return Start(context.Background(), d, origin, web, PublicConfig{}, now)
}

func Start(ctx context.Context, d *db.DB, origin string, web fs.FS, public PublicConfig, now func() time.Time, trustedProxies ...string) (http.Handler, error) {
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
	public.Name = strings.TrimSpace(public.Name)
	if public.Name == "" {
		public.Name = "Dayeye"
	}
	public.Logo = strings.TrimSpace(public.Logo)
	a := &app{
		public: public, d: d, sessions: s, store: store, now: now,
		devices: auth.NewDeviceFlow(store.IssueDevice),
		limit:   auth.NewLimiter(12, time.Minute),
	}
	origins := []string{origin}
	if origin == "http://127.0.0.1:8080" {
		origins = append(origins, "http://127.0.0.1:5173")
	}
	r, err := transport.NewRouter(transport.RouterOptions{
		TrustedOrigins: origins, TrustedProxies: trustedProxies, HSTS: s.Cookie.Secure,
		CrossOriginDenied: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fail(w, r, 403) }),
	})
	if err != nil {
		return nil, err
	}
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/oauth/authorize" || r.URL.Path == "/login" {
				w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
				w.Header().Set("Referrer-Policy", "no-referrer")
			}
			next.ServeHTTP(w, r)
		})
	})
	r.Post("/oauth/device", a.devices.StartHandlerWithIP(origin, transport.ClientIP))
	r.Post("/oauth/token", a.devices.TokenHandler)
	r.Group(func(api chi.Router) {
		api.Use(a.authenticate(origins), s.LoadAndSave)
		api.Post("/api/device/approve", a.approve)
		api.Post("/api/oauth/device/approve", a.approve)
		a.api(api)
	})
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
	r.HandleFunc("/api/*", func(w http.ResponseWriter, r *http.Request) { fail(w, r, 404) })
	if ctx.Done() != nil {
		go store.RunCleanup(ctx, 5*time.Minute)
	}
	return r, nil
}

type response[T any] struct{ Body T }

func ok[T any](body T) (*response[T], error) { return &response[T]{body}, nil }

type empty struct{}

func operation(method, path, tag, id, summary string, status int) huma.Operation {
	return huma.Operation{Method: method, Path: "/api/" + path, Tags: []string{tag}, OperationID: tag + "-" + id, Summary: summary, DefaultStatus: status, MaxBodyBytes: 32768}
}

// Keep malformed JSON and schema errors on the same 422 contract. Huma
// commits the HTTP status separately after transforming the response body.
type apiContext = huma.Context
type bodyContext struct{ apiContext }

func (c bodyContext) Unwrap() huma.Context { return c.apiContext }
func (c bodyContext) SetStatus(status int) {
	if status == http.StatusBadRequest {
		status = http.StatusUnprocessableEntity
	}
	c.apiContext.SetStatus(status)
}

func transformProblem(ctx huma.Context, _ string, v any) (any, error) {
	switch e := v.(type) {
	case *problem:
		return e.identify(ctx.Context()), nil
	case *huma.ErrorModel:
		status := e.Status
		if status == 400 && ctx.Operation().RequestBody != nil {
			status = 422
		}
		p := failure(status)
		if status == 422 {
			for _, detail := range e.Errors {
				key := strings.TrimPrefix(detail.Location, "body.")
				// Huma reports missing properties at the parent object.
				if key == "body" {
					if name, ok := strings.CutPrefix(detail.Message, "expected required property "); ok {
						key, _, _ = strings.Cut(name, " ")
					}
				}
				p.Fields[key] = "invalid"
			}
			if len(p.Fields) == 0 {
				p.Fields["body"] = "invalid"
			}
		}
		return p.identify(ctx.Context()), nil
	}
	return v, nil
}

func (a *app) api(r chi.Router) huma.API {
	cfg := huma.DefaultConfig("Dayeye", "1.0.0")
	cfg.CreateHooks = nil
	cfg.Transformers = []huma.Transformer{transformProblem}
	api := transport.NewAPI(r, cfg)
	api.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		if ctx.Operation().RequestBody != nil {
			ctx = bodyContext{ctx}
		}
		next(ctx)
	})
	huma.Register(api, operation("GET", "health", "system", "health", "Check database readiness", 200), func(ctx context.Context, _ *empty) (*response[map[string]bool], error) {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		if a.d.Pool().PingContext(ctx) != nil {
			return nil, failure(503)
		}
		return ok(map[string]bool{"ready": true})
	})
	huma.Register(api, operation("GET", "setup", "setup", "status", "Read application setup status", 200), a.status)
	huma.Register(api, operation("POST", "setup", "setup", "create", "Create the first administrator", 201), a.setup)
	huma.Register(api, operation("POST", "session", "session", "login", "Sign in", 200), a.login)
	huma.Register(api, operation("DELETE", "session", "session", "logout", "Sign out", 204), a.logout)
	huma.Register(api, operation("POST", "password", "session", "password", "Change password", 204), a.changePassword)
	huma.Register(api, operation("GET", "me", "session", "me", "Read current identity", 200), a.me)
	return api
}

func OpenAPI() ([]byte, error) {
	a := &app{}
	return json.Marshal(a.api(chi.NewRouter()).OpenAPI())
}
