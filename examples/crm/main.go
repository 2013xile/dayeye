package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"
	_ "time/tzdata"

	"example.com/dayeye-crm/server"
	"github.com/2013xile/dayeye/core/cli"
	"github.com/2013xile/dayeye/core/config"
	transport "github.com/2013xile/dayeye/core/server"
	"github.com/spf13/cobra"
)

//go:embed web/dist
var files embed.FS

type settings struct {
	Demo        bool   `koanf:"dayeye_demo_mode"`
	Addr        string `koanf:"dayeye_addr"`
	Socket      string `koanf:"dayeye_socket"`
	Origin      string `koanf:"dayeye_origin"`
	DataDir     string `koanf:"dayeye_data_dir"`
	Timezone    string `koanf:"dayeye_timezone"`
	DatabaseURL string `koanf:"database_url"`
	APIURL      string `koanf:"dayeye_api_url"`
	Session     string `koanf:"dayeye_session"`
}

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		log.Fatal(err)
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
	cfg, err := config.Load(settings{Addr: "127.0.0.1:8080", DataDir: "./data", Timezone: "Asia/Shanghai"}, config.Options{File: os.Getenv("DAYEYE_CONFIG"), EnvFile: ".env"})
	if err != nil {
		return errors.New("invalid application configuration")
	}
	web, _ := fs.Sub(files, "web/dist")
	if cfg.APIURL == "" {
		cfg.APIURL = "http://" + cfg.Addr
	}
	if cfg.Origin == "" {
		cfg.Origin = cfg.APIURL
		if _, err := fs.Stat(web, "index.html"); err != nil && os.Getenv("DAYEYE_API_URL") == "" {
			cfg.Origin = "http://127.0.0.1:5173"
		}
	}
	if len(args) > 0 && args[0] == "cli" {
		spec, err := server.OpenAPI()
		if err != nil {
			return err
		}
		root := &cobra.Command{Use: "cli", SilenceErrors: true, SilenceUsage: true}
		err = cli.MountOpenAPI(root, spec, cli.Options{BaseURL: cfg.APIURL, AuthProvider: func(r *http.Request) error {
			r.Header.Set("Origin", cfg.Origin)
			if cfg.Session != "" {
				r.AddCookie(&http.Cookie{Name: "session", Value: cfg.Session})
			}
			return nil
		}})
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
		return errors.New("invalid DAYEYE_TIMEZONE")
	}
	if cfg.DatabaseURL == "" {
		cfg.DatabaseURL = "sqlite:" + cfg.DataDir + "/app.sqlite"
	}
	d, err := server.Open(cfg.DatabaseURL)
	if err != nil {
		return errors.New("database configuration failed")
	}
	defer d.Close()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	h, err := server.Start(ctx, d, cfg.Origin, web, func() time.Time { return businessClock(zone) }, cfg.Demo)
	if err != nil {
		return fmt.Errorf("database migration/startup failed (%T), check database permissions and version", err)
	}
	return transport.ListenAndServe(ctx, transport.Config{Addr: cfg.Addr, Socket: cfg.Socket}, h)
}
