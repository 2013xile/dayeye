package server

import (
	"cmp"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"runtime/debug"
	"time"

	"github.com/2013xile/dayeye/core/log"
	"github.com/go-chi/chi/v5/middleware"
)

var requestIDPattern = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,64}$`)

func accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		const header = "X-Request-Id"
		id := r.Header.Get(header)
		if !requestIDPattern.MatchString(id) || len(r.Header.Values(header)) != 1 {
			var buf [16]byte
			rand.Read(buf[:])
			id = hex.EncodeToString(buf[:])
		}
		w.Header().Set(header, id)
		ctx := log.WithRequestID(r.Context(), id)
		logger := log.FromContext(ctx).With("request_id", id)
		ctx = log.WithLogger(ctx, logger)
		method, path := r.Method, r.URL.Path
		out := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		defer func() {
			if p := recover(); p != nil {
				logger.ErrorContext(ctx, "panic", "method", method, "path", path, "panic", fmt.Sprint(p), "stack", string(debug.Stack()))
				if out.Status() == 0 {
					http.Error(out, http.StatusText(500), 500)
				}
			}
			status := cmp.Or(out.Status(), http.StatusOK)
			level := slog.LevelInfo
			switch {
			case status >= 500:
				level = slog.LevelError
			case status >= 400:
				level = slog.LevelWarn
			case path == "/api/health":
				level = slog.LevelDebug
			}
			logger.Log(ctx, level, "http", "method", method, "path", path, "status", status, "bytes", out.BytesWritten(), "duration_ms", time.Since(start).Milliseconds())
		}()
		next.ServeHTTP(out, r.WithContext(ctx))
	})
}
