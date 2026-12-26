// Package testdb isolates database tests in disposable schemas.
package testdb

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/url"
	"os"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
)

func Postgres(t *testing.T) string {
	t.Helper()
	return isolated(t, "TEST_DATABASE_URL", postgres.Driver)
}

func MySQL(t *testing.T) string {
	t.Helper()
	return isolated(t, "TEST_MYSQL_URL", mysql.Driver)
}

var Drivers = []db.Driver{sqlite.Driver, postgres.Driver, mysql.Driver}

func isolated(t *testing.T, key string, driver db.Driver) string {
	t.Helper()
	raw := os.Getenv(key)
	if raw == "" {
		t.Skipf("set %s to run integration tests", key)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.Open(db.Config{URL: raw}, driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	name := fmt.Sprintf("dayeye_%x", rand.Text())
	if _, err := pool.Exec(t.Context(), "CREATE SCHEMA "+name); err != nil {
		t.Fatal(err)
	}
	drop := "DROP SCHEMA " + name
	if pool.Dialect() == db.Postgres {
		drop += " CASCADE"
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(), drop); err != nil {
			t.Error(err)
		}
	})
	if pool.Dialect() == db.MySQL {
		u.Path = "/" + name
		return u.String()
	}
	q := u.Query()
	q.Set("search_path", name)
	u.RawQuery = q.Encode()
	return u.String()
}
