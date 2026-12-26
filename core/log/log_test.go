package log

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestLevelsAndFormats(t *testing.T) {
	levels := []string{"DEBUG", "INFO", "WARN", "ERROR"}
	for i, level := range levels {
		for _, format := range []string{"Text", "JSON"} {
			t.Run(level+"/"+format, func(t *testing.T) {
				var out bytes.Buffer
				logger, err := New(Config{Level: level, Format: format, Output: &out})
				if err != nil {
					t.Fatal(err)
				}
				for _, l := range []slog.Level{slog.LevelDebug, slog.LevelInfo, slog.LevelWarn, slog.LevelError} {
					logger.Log(t.Context(), l, "sample")
				}
				lines := strings.Split(strings.TrimSpace(out.String()), "\n")
				if len(lines) != len(levels)-i {
					t.Fatal(lines)
				}
				for j, line := range lines {
					want := levels[i+j]
					if format == "JSON" {
						var entry struct{ Level, Msg string }
						if json.Unmarshal([]byte(line), &entry) != nil || entry.Level != want || entry.Msg != "sample" {
							t.Fatal(line)
						}
					} else if !strings.Contains(line, "level="+want+" msg=sample") {
						t.Fatal(line)
					}
				}
			})
		}
	}
}

func TestRedaction(t *testing.T) {
	for _, format := range []string{"text", "json"} {
		var out bytes.Buffer
		l, err := New(Config{Format: format, Output: &out})
		if err != nil {
			t.Fatal(err)
		}
		keys := []string{"Password", "passwd", "client_SECRET", "access_token", "Authorization", "Set-Cookie", "api_key", "APIKey", "private_key", "session_id", "credentials"}
		attrs := []slog.Attr{}
		for _, key := range keys {
			attrs = append(attrs, slog.String(key, "hidden"))
		}
		l.With("authToken", "hidden").WithGroup("service").LogAttrs(t.Context(), slog.LevelInfo, "test", slog.GroupAttrs("child", attrs...), slog.Group("secret", "nested", "hidden"), slog.String("name", "visible"))
		if s := out.String(); strings.Contains(s, "hidden") || !strings.Contains(s, "visible") || strings.Count(s, "[REDACTED]") != len(keys)+2 {
			t.Error(s)
		}
	}
}

func TestInitAndContext(t *testing.T) {
	old := slog.Default()
	defer slog.SetDefault(old)
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("LOG_FORMAT", "")
	if got := FromEnv(); got.Level != "info" || got.Format != "text" || got.Output != nil {
		t.Fatal(got)
	}
	for _, bad := range []Config{{Level: "trace"}, {Format: "yaml"}} {
		if _, err := Init(bad); err == nil || slog.Default() != old {
			t.Fatal(bad)
		}
	}
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("LOG_FORMAT", "json")
	var out bytes.Buffer
	cfg := FromEnv()
	cfg.Output = &out
	logger, err := Init(cfg)
	ctx := t.Context()
	if err != nil || FromContext(ctx) != logger || RequestID(ctx) != "" {
		t.Fatal(err)
	}
	slog.Debug("enabled")
	if !json.Valid(out.Bytes()) {
		t.Fatal(out.String())
	}
	ctx = WithLogger(WithRequestID(ctx, "123"), old)
	if FromContext(ctx) != old || RequestID(ctx) != "123" {
		t.Fatal("context values lost")
	}
}
