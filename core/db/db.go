// Package db opens independent Laravel database pools and snapshots SQLite files.
package db

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"go.laravel.com/db"
	_ "go.laravel.com/db/sqlite" // Register database/sql for read-only snapshots.
)

// Open uses only the drivers supplied by the caller.
func Open(url string, drivers ...db.Driver) (*db.DB, error) {
	if rest, ok := strings.CutPrefix(url, "sqlite:"); ok {
		path, _, _ := strings.Cut(strings.TrimPrefix(rest, "//"), "?")
		if path == "" {
			return nil, errors.New("missing SQLite path")
		}
		if path != ":memory:" {
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				return nil, err
			}
		}
	}
	return db.Open(db.Config{URL: url}, drivers...)
}

func Migrate(ctx context.Context, d *db.DB, migrations []db.Migration) error {
	_, err := (db.Migrator{DB: d, Migrations: migrations}).Migrate(ctx)
	return err
}

// Snapshot creates a private, consistent copy including committed WAL frames.
// The source must exist and the destination must be new.
func Snapshot(ctx context.Context, srcPath, dstPath string) error {
	path, err := filepath.Abs(srcPath)
	if err != nil {
		return err
	}
	uri := url.URL{Scheme: "file", Path: filepath.ToSlash(path), RawQuery: "mode=ro&_pragma=busy_timeout(5000)"}
	pool, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return err
	}
	defer pool.Close()
	if err = pool.PingContext(ctx); err != nil {
		return err
	}
	f, err := os.OpenFile(dstPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if err = f.Close(); err == nil {
		_, err = pool.ExecContext(ctx, "VACUUM INTO ?", dstPath)
	}
	if err != nil {
		os.Remove(dstPath)
	}
	return err
}
