package server

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/url"
	"os"
	"testing"

	"go.laravel.com/db"
)

func testURL(t *testing.T) string {
	raw := os.Getenv("TEST_DATABASE_URL")
	if raw == "" {
		return "sqlite:" + t.TempDir() + "/app.sqlite"
	}
	u, e := url.Parse(raw)
	check(t, e)
	d, e := Open(raw)
	check(t, e)
	name := fmt.Sprintf("test_%x", []byte(rand.Text()))
	_, e = d.Exec(t.Context(), "CREATE SCHEMA "+name)
	check(t, e)
	drop := "DROP SCHEMA " + name
	if d.Dialect() == db.Postgres {
		drop += " CASCADE"
	}
	t.Cleanup(func() {
		defer d.Close()
		_, e := d.Exec(context.Background(), drop)
		check(t, e)
	})
	if d.Dialect() == db.MySQL {
		u.Path = "/" + name
		return u.String()
	}
	q := u.Query()
	q.Set("search_path", name)
	u.RawQuery = q.Encode()
	return u.String()
}
