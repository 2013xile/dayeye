package server

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/url"
	"os"
	"testing"

	"example.com/dayeye-crm/database/migrations"
	database "github.com/2013xile/dayeye/core/db"
	"go.laravel.com/db"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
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
func probe(t *testing.T, url string) *db.DB {
	d, e := Open(url)
	check(t, e)
	t.Cleanup(func() { d.Close() })
	return d
}
func TestDrivers(t *testing.T) {
	ctx := t.Context()
	u := testURL(t)
	d := probe(t, u)
	q := "select sqlite_version()"
	if d.Dialect() == db.Postgres {
		q = "show server_version"
	} else if d.Dialect() == db.MySQL {
		q = "SELECT VERSION()"
	}
	v, e := d.SelectOne[string](ctx, q)
	check(t, e)
	t.Log(d.Dialect(), v)
	_, e = d.Exec(ctx, "CREATE TABLE probe (n integer)")
	check(t, e)
	_, e = d.Exec(ctx, "INSERT INTO probe VALUES (?)", 1)
	check(t, e)
	tx, e := d.Begin(ctx)
	check(t, e)
	_, e = tx.Exec(ctx, "UPDATE probe SET n=2")
	check(t, e)
	check(t, tx.Rollback(ctx))
	check(t, d.Close())
	n, e := probe(t, u).SelectOne[int](ctx, "SELECT n FROM probe")
	check(t, e)
	if n != 1 {
		t.Fatal(n)
	}
}

func TestMigrations(t *testing.T) {
	for _, dsn := range []string{"sqlite:" + t.TempDir() + "/app.sqlite", testURL(t)} {
		d := probe(t, dsn)
		ctx := t.Context()
		for range 2 {
			check(t, database.Migrate(ctx, d, migrations.All))
		}
		n, err := d.SelectOne[int](ctx, "SELECT count(*) FROM migrations")
		check(t, err)
		if n != len(migrations.All) {
			t.Fatal(n)
		}
		if _, err = d.Exec(ctx, "INSERT INTO settings VALUES(2,'invalid')"); err == nil {
			t.Fatal("singleton constraint missing")
		}
		if _, err = d.Exec(ctx, "INSERT INTO user_identities VALUES('p','sub','unknown')"); err == nil {
			t.Fatal("foreign key missing")
		}
	}
}
