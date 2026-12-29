package db

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/2013xile/dayeye/core/internal/testdb"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/sqlite"
)

func migrated(t *testing.T, dsn string) *db.DB {
	t.Helper()
	d, err := Open(dsn, testdb.Drivers...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	migrations := []db.Migration{{Name: "001_probe", Run: func(ctx context.Context) error {
		_, err := db.Exec(ctx, "CREATE TABLE probe (n INTEGER)")
		return err
	}}}
	for range 2 {
		if err := Migrate(t.Context(), d, migrations); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.Exec(t.Context(), "INSERT INTO probe VALUES (?)", 42); err != nil {
		t.Fatal(err)
	}
	return d
}
func TestExplicitDrivers(t *testing.T) {
	if _, err := Open("mysql://localhost/test", sqlite.Driver); err == nil {
		t.Fatal("unrequested driver available")
	}
}
func TestPostgres(t *testing.T) { testMigration(t, testdb.Postgres(t)) }
func TestMySQL(t *testing.T)    { testMigration(t, testdb.MySQL(t)) }
func testMigration(t *testing.T, dsn string) {
	d := migrated(t, dsn)
	if n, err := d.SelectOne[int](t.Context(), "SELECT n FROM probe"); n != 42 || err != nil {
		t.Fatal(n, err)
	}
}
func TestSnapshot(t *testing.T) {
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "data", "live.db"), filepath.Join(dir, "copy's.db")
	d := migrated(t, "sqlite:"+src)
	info, err := os.Stat(filepath.Dir(src))
	if err != nil || info.Mode().Perm() != 0700 {
		t.Fatal(info, err)
	}
	ctx := t.Context()
	if mode, err := d.SelectOne[string](ctx, "PRAGMA journal_mode"); err != nil || mode != "wal" {
		t.Fatal(mode, err)
	}
	if ms, err := d.SelectOne[int](ctx, "PRAGMA busy_timeout"); err != nil || ms != 5000 {
		t.Fatal(ms, err)
	}
	if err := Snapshot(ctx, src, dst); err != nil {
		t.Fatal(err)
	}
	if err := Snapshot(ctx, src, dst); err == nil {
		t.Fatal("overwrote snapshot")
	}
	if _, err = d.Exec(ctx, "DELETE FROM probe"); err != nil {
		t.Fatal(err)
	}
	other, err := Open("sqlite:"+dst, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if n, err := other.SelectOne[int](ctx, "SELECT n FROM probe"); n != 42 || err != nil {
		t.Fatal(n, err)
	}
}

func TestMySQLRegistration(t *testing.T) {
	d, err := Open("mysql://localhost/test", mysql.Driver)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if d.Dialect() != db.MySQL {
		t.Fatal(d.Dialect())
	}
}

func TestPoolSettings(t *testing.T) {
	file := "sqlite:" + t.TempDir() + "/test.db"
	for _, tc := range []struct {
		url        string
		open, want int
	}{
		{file, 0, 1}, {file, 4, 4}, {"sqlite::memory:", 3, 1}, {"mysql://localhost/test", 0, 25}, {"postgres://localhost/test", 0, 25}, {"postgresql://localhost/test", 6, 6},
	} {
		d, err := OpenWithPool(tc.url, PoolConfig{MaxOpenConns: tc.open}, testdb.Drivers...)
		if err != nil {
			t.Fatal(err)
		}
		if n := d.Pool().Stats().MaxOpenConnections; n != tc.want {
			t.Errorf("%s: got %d, want %d", tc.url, n, tc.want)
		}
		d.Close()
	}
}
