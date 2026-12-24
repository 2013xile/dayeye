package main

import (
	"cmp"
	"context"
	"embed"
	"errors"
	"example.com/dayeye-app/server"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"
)

//go:embed web/dist
var files embed.FS

func main() {
	addr := cmp.Or(os.Getenv("APP_ADDR"), "127.0.0.1:8080")
	web, _ := fs.Sub(files, "web/dist")
	origin := os.Getenv("APP_ORIGIN")
	if origin == "" {
		origin = "http://" + addr
		if _, e := fs.Stat(web, "index.html"); e != nil {
			origin = "http://127.0.0.1:5173"
		}
	}
	zone, e := time.LoadLocation(cmp.Or(os.Getenv("APP_TIMEZONE"), "Asia/Shanghai"))
	if e != nil {
		log.Fatal("invalid APP_TIMEZONE")
	}
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		dir := cmp.Or(os.Getenv("APP_DATA_DIR"), "./data")
		if e := os.MkdirAll(dir, 0700); e != nil {
			log.Fatal(e)
		}
		url = "sqlite:" + dir + "/app.sqlite"
	}
	d, e := server.Open(url)
	if e != nil {
		log.Fatal("database configuration failed")
	}
	defer d.Close()
	h, e := server.New(d, origin, web, func() time.Time { return businessClock(zone) }, os.Getenv("APP_DEMO_MODE") == "true")
	if e != nil {
		log.Fatalf("database migration/startup failed (%T), check database permissions and version", e)
	}
	s := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		var err error
		if socket := os.Getenv("APP_SOCKET"); socket != "" {
			var l net.Listener
			l, err = net.Listen("unix", socket)
			if err == nil {
				err = s.Serve(l)
			}
		} else {
			log.Print("http://", addr)
			err = s.ListenAndServe()
		}
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("check APP_ADDR: ", err)
		}
	}()
	<-ctx.Done()
	timeout, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.Shutdown(timeout); err != nil {
		log.Print(err)
	}
}
