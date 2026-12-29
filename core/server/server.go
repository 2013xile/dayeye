// Package server connects chi, Huma and Go's HTTP server for business apps.
package server

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type RouterOptions struct {
	TrustedProxies []string
	HSTS           bool
	// MaxBodyBytes defaults to 1 MiB. Negative values disable the router limit.
	MaxBodyBytes      int64
	TrustedOrigins    []string
	CrossOriginDenied http.Handler
	// BypassPatterns uses net/http ServeMux syntax. Only exempt routes that
	// authenticate explicitly and never accept browser session credentials.
	BypassPatterns []string
}

func NewRouter(opts RouterOptions) (chi.Router, error) {
	trusted, err := parseProxies(opts.TrustedProxies)
	if err != nil {
		return nil, err
	}
	protection := http.NewCrossOriginProtection()
	if opts.CrossOriginDenied != nil {
		protection.SetDenyHandler(opts.CrossOriginDenied)
	}
	for _, origin := range opts.TrustedOrigins {
		if err := protection.AddTrustedOrigin(origin); err != nil {
			return nil, err
		}
	}
	for _, pattern := range opts.BypassPatterns {
		protection.AddInsecureBypassPattern(pattern)
	}
	r := chi.NewRouter()
	r.Use(accessLog, trusted.middleware(opts.HSTS, opts.MaxBodyBytes), protection.Handler, middleware.Compress(5))
	return r, nil
}

func NewAPI(r chi.Router, cfg huma.Config) huma.API { return humachi.New(r, cfg) }

// MountSPA serves fingerprinted assets and a revalidated HTML shell. Unknown
// API routes, missing assets and non-navigation requests keep their 404s.
func MountSPA(r chi.Router, distFS fs.FS) error {
	index, err := fs.ReadFile(distFS, "index.html")
	if err != nil {
		return err
	}
	files := http.FileServerFS(distFS)
	r.Get("/assets/*", func(w http.ResponseWriter, req *http.Request) {
		name := strings.TrimPrefix(req.URL.Path, "/")
		if st, err := fs.Stat(distFS, name); err != nil || !st.Mode().IsRegular() {
			http.NotFound(w, req)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		files.ServeHTTP(w, req)
	})
	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		path := req.URL.Path
		accept := req.Header.Get("Accept")
		if (req.Method != "GET" && req.Method != "HEAD") || path == "/api" || strings.HasPrefix(path, "/api/") ||
			(accept != "" && !strings.Contains(accept, "text/html") && !strings.Contains(accept, "*/*")) {
			http.NotFound(w, req)
			return
		}
		if w.Header().Get("Cache-Control") == "" {
			w.Header().Set("Cache-Control", "no-cache")
		}
		http.ServeContent(w, req, "index.html", time.Time{}, bytes.NewReader(index))
	})
	return nil
}

type Config struct {
	Addr, Socket                                              string
	ShutdownTimeout                                           time.Duration
	ReadHeaderTimeout, ReadTimeout, WriteTimeout, IdleTimeout time.Duration
}

func listen(cfg Config) (net.Listener, error) {
	path := cmp.Or(cfg.Socket, os.Getenv("SOCKET"))
	if path == "" {
		return net.Listen("tcp", cmp.Or(cfg.Addr, os.Getenv("ADDR"), "127.0.0.1:8080"))
	}
	if st, err := os.Lstat(path); err == nil {
		if st.Mode()&os.ModeSocket == 0 {
			return nil, fmt.Errorf("refusing to remove non-socket %s", path)
		}
		conn, err := net.DialTimeout("unix", path, time.Second)
		if err == nil {
			conn.Close()
			return nil, fmt.Errorf("socket %s already in use", path)
		}
		if !errors.Is(err, syscall.ECONNREFUSED) {
			return nil, err
		}
		if err = os.Remove(path); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	// Go's UnixListener removes its socket on close.
	ln, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	if err = os.Chmod(path, 0600); err != nil {
		ln.Close()
		return nil, err
	}
	return ln, nil
}

// ListenAndServe drains active requests on cancellation, SIGTERM or SIGINT.
func ListenAndServe(ctx context.Context, cfg Config, handler http.Handler) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	ln, err := listen(cfg)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: cmp.Or(cfg.ReadHeaderTimeout, 5*time.Second),
		ReadTimeout:       cmp.Or(cfg.ReadTimeout, 30*time.Second),
		WriteTimeout:      cmp.Or(cfg.WriteTimeout, 60*time.Second),
		IdleTimeout:       cmp.Or(cfg.IdleTimeout, 90*time.Second),
	}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ln) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		drain, cancel := context.WithTimeout(context.Background(), cmp.Or(cfg.ShutdownTimeout, 10*time.Second))
		defer cancel()
		if err := srv.Shutdown(drain); err != nil {
			srv.Close()
			return err
		}
		if err := <-done; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
