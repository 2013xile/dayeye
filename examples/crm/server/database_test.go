package server

import (
	"slices"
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
	d := probe(t, testURL(t))
	ctx := t.Context()
	for range 2 {
		check(t, database.Migrate(ctx, d, migrations.All))
	}
	names, err := d.Select[string](ctx, "SELECT migration FROM migrations ORDER BY id")
	check(t, err)
	if want := []string{"001_init", "002_crm"}; !slices.Equal(names, want) {
		t.Fatalf("migrations = %v, want %v", names, want)
	}
	for _, table := range []string{"settings", "users", "sessions"} {
		exists, err := d.Schema().HasTable(ctx, table)
		check(t, err)
		if !exists {
			t.Errorf("missing table %s", table)
		}
	}
	if _, err = d.Exec(ctx, "INSERT INTO settings VALUES(2,'invalid')"); err == nil {
		t.Fatal("singleton constraint missing")
	}
	if exists, err := d.Schema().HasTable(ctx, "user_identities"); err != nil || exists {
		t.Fatal("unexpected identity table", err)
	}
}
