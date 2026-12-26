// Package log configures structured stderr logging for Dayeye applications.
package log

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
)

type Config struct {
	Level  string
	Format string
	Output io.Writer
}

func FromEnv() Config {
	return Config{Level: cmp.Or(os.Getenv("LOG_LEVEL"), "info"), Format: cmp.Or(os.Getenv("LOG_FORMAT"), "text")}
}

func New(cfg Config) (*slog.Logger, error) {
	var level slog.Level
	switch strings.ToLower(cfg.Level) {
	case "debug":
		level = slog.LevelDebug
	case "", "info":
		level = slog.LevelInfo
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		return nil, fmt.Errorf("invalid LOG_LEVEL %q (debug, info, warn or error)", cfg.Level)
	}
	opts := &slog.HandlerOptions{Level: level, ReplaceAttr: redact}
	out := cfg.Output
	if out == nil {
		out = os.Stderr
	}
	switch strings.ToLower(cfg.Format) {
	case "", "text":
		return slog.New(slog.NewTextHandler(out, opts)), nil
	case "json":
		return slog.New(slog.NewJSONHandler(out, opts)), nil
	default:
		return nil, fmt.Errorf("invalid LOG_FORMAT %q (text or json)", cfg.Format)
	}
}

func Init(cfg Config) (*slog.Logger, error) {
	l, err := New(cfg)
	if err == nil {
		slog.SetDefault(l)
	}
	return l, err
}

func sensitive(key string) bool {
	key = strings.ToLower(key)
	for _, term := range []string{"password", "passwd", "secret", "token", "authorization", "cookie", "api_key", "apikey", "private_key", "session_id", "credential"} {
		if strings.Contains(key, term) {
			return true
		}
	}
	return false
}

// ReplaceAttr visits leaf attributes, passing their enclosing group names.
func redact(groups []string, a slog.Attr) slog.Attr {
	for _, group := range groups {
		if sensitive(group) {
			return slog.String(a.Key, "[REDACTED]")
		}
	}
	if sensitive(a.Key) {
		return slog.String(a.Key, "[REDACTED]")
	}
	return a
}

type requestIDKey struct{}
type loggerKey struct{}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}
func WithLogger(ctx context.Context, l *slog.Logger) context.Context {
	return context.WithValue(ctx, loggerKey{}, l)
}
func FromContext(ctx context.Context) *slog.Logger {
	if l, _ := ctx.Value(loggerKey{}).(*slog.Logger); l != nil {
		return l
	}
	return slog.Default()
}
