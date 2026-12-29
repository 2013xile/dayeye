package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
	_ "time/tzdata"

	"example.com/dayeye-app/server"
	"github.com/2013xile/dayeye/core/cli"
	"github.com/2013xile/dayeye/core/config"
	database "github.com/2013xile/dayeye/core/db"
	"github.com/2013xile/dayeye/core/log"
	transport "github.com/2013xile/dayeye/core/server"
	"github.com/spf13/cobra"
)

//go:embed web/dist
var files embed.FS

//go:embed config.toml
var defaultConfig []byte

type settings struct {
	server.PublicConfig `koanf:",squash"`
	LogLevel            string        `koanf:"log_level"`
	LogFormat           string        `koanf:"log_format"`
	Addr                string        `koanf:"addr"`
	Socket              string        `koanf:"socket"`
	Origin              string        `koanf:"origin"`
	DataDir             string        `koanf:"data_dir"`
	Timezone            string        `koanf:"timezone"`
	DatabaseURL         string        `koanf:"database_url"`
	APIURL              string        `koanf:"api_url"`
	Session             string        `koanf:"session"`
	TrustedProxies      []string      `koanf:"trusted_proxies"`
	MaxOpenConns        int           `koanf:"db_max_open_conns"`
	MaxIdleConns        int           `koanf:"db_max_idle_conns"`
	ConnMaxLifetime     time.Duration `koanf:"db_conn_max_lifetime"`
}

func loadSettings() (settings, error) {
	path := os.Getenv("CONFIG")
	opts := config.Options{EmbeddedTOML: defaultConfig, File: "config.toml", EnvFile: ".env"}
	opts.Normalize = func(key string, value any) (any, error) {
		if key == "trusted_proxies" {
			return transport.TrustedProxyList(value)
		}
		return value, nil
	}
	if path != "" {
		opts.File = path
		opts.Strict = true
	}
	return config.Load(settings{Addr: "127.0.0.1:8080", DataDir: "./data", Timezone: "UTC"}, opts)
}

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		slog.Error("application failed", "error", err)
		os.Exit(1)
	}
}
func run(ctx context.Context, args []string) error {
	if len(args) == 1 && args[0] == "openapi" {
		spec, err := server.OpenAPI()
		if err != nil {
			return err
		}
		fmt.Println(string(spec))
		return nil
	}
	cfg, err := loadSettings()
	if err != nil {
		return fmt.Errorf("invalid application configuration: %w", err)
	}
	if _, err := log.Init(log.Config{Level: cfg.LogLevel, Format: cfg.LogFormat}); err != nil {
		return err
	}
	web, _ := fs.Sub(files, "web/dist")
	if cfg.APIURL == "" {
		cfg.APIURL = "http://" + cfg.Addr
	}
	if cfg.Origin == "" {
		cfg.Origin = cfg.APIURL
		if _, err := fs.Stat(web, "index.html"); err != nil && os.Getenv("API_URL") == "" {
			cfg.Origin = "http://127.0.0.1:5173"
		}
	}
	if len(args) > 0 && args[0] == "cli" {
		spec, err := server.OpenAPI()
		if err != nil {
			return err
		}
		root := &cobra.Command{Use: "cli", SilenceErrors: true, SilenceUsage: true}
		exe, _ := os.Executable()
		name := strings.TrimSuffix(filepath.Base(exe), ".exe")
		opts := cli.MountDeviceAuth(root, cli.DeviceAuthOptions{AppName: name, DefaultURL: cfg.APIURL})
		provider := opts.AuthProvider
		opts.AuthProvider = func(r *http.Request) error {
			if err := provider(r); err != nil {
				return err
			}
			origin := r.URL.Scheme + "://" + r.URL.Host
			if origin == strings.TrimRight(cfg.APIURL, "/") {
				if cfg.Session != "" && r.Header.Get("Authorization") == "" {
					r.AddCookie(&http.Cookie{Name: "session", Value: cfg.Session})
				}
				origin = cfg.Origin
			}
			r.Header.Set("Origin", origin)
			return nil
		}
		err = cli.MountOpenAPI(root, spec, opts)
		if err != nil {
			return err
		}
		root.SetArgs(append([]string{}, args[1:]...))
		return root.ExecuteContext(ctx)
	}
	if len(args) > 0 && (args[0] != "serve" || len(args) > 1) {
		return errors.New("usage: serve | openapi | cli [command]")
	}
	zone, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		return fmt.Errorf("invalid TIMEZONE: %w", err)
	}
	if cfg.DatabaseURL == "" {
		cfg.DatabaseURL = "sqlite:" + cfg.DataDir + "/app.sqlite"
	}
	d, err := server.OpenWithPool(cfg.DatabaseURL, database.PoolConfig{MaxOpenConns: cfg.MaxOpenConns, MaxIdleConns: cfg.MaxIdleConns, ConnMaxLifetime: cfg.ConnMaxLifetime})
	if err != nil {
		return cfg.startupError("database configuration failed", err)
	}
	defer d.Close()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	h, err := server.Start(ctx, d, cfg.Origin, web, cfg.PublicConfig, func() time.Time { return time.Now().In(zone) }, cfg.TrustedProxies...)
	if err != nil {
		return cfg.startupError("database migration/startup failed", err)
	}
	slog.Info("starting server", "addr", cfg.Addr, "socket", cfg.Socket)
	defer slog.Info("server stopped")
	return transport.ListenAndServe(ctx, transport.Config{Addr: cfg.Addr, Socket: cfg.Socket}, h)
}

// Driver errors can include the DSN or its user information in plain text.
func (cfg settings) startupError(stage string, err error) error {
	message := err.Error()
	secrets := []string{cfg.DatabaseURL, cfg.Session}
	if u, e := url.Parse(cfg.DatabaseURL); e == nil && u.User != nil {
		password, _ := u.User.Password()
		secrets = append(secrets, u.User.String(), password)
	}
	for _, secret := range secrets {
		if secret != "" {
			message = strings.ReplaceAll(message, secret, "[REDACTED]")
		}
	}
	return fmt.Errorf("%s: %s", stage, message)
}
