// Package db opens independent Laravel database pools and snapshots SQLite files.
package db

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.laravel.com/db"
	_ "go.laravel.com/db/sqlite" // Register database/sql for read-only snapshots.
)

// Open uses only the drivers supplied by the caller.
func Open(url string, drivers ...db.Driver) (*db.DB, error) {
	return OpenWithPool(url, PoolConfig{}, drivers...)
}

// PoolConfig overrides driver-specific defaults. Zero values use the defaults.
type PoolConfig struct {
	MaxOpenConns, MaxIdleConns       int
	ConnMaxLifetime, ConnMaxIdleTime time.Duration
}

// OpenWithPool keeps in-memory SQLite pinned to its single permanent connection.
func OpenWithPool(url string, pool PoolConfig, drivers ...db.Driver) (*db.DB, error) {
	if pool.MaxOpenConns < 0 || pool.MaxIdleConns < 0 || pool.ConnMaxLifetime < 0 || pool.ConnMaxIdleTime < 0 {
		return nil, errors.New("database pool settings cannot be negative")
	}
	scheme, rest, _ := strings.Cut(url, ":")
	switch strings.ToLower(scheme) {
	case "sqlite":
		path, _, _ := strings.Cut(strings.TrimPrefix(rest, "//"), "?")
		if path == "" {
			return nil, errors.New("missing SQLite path")
		}
		if path != ":memory:" {
			pool.MaxOpenConns = cmp.Or(pool.MaxOpenConns, 1)
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				return nil, err
			}
		}
	case "postgres", "postgresql", "mysql":
		pool.MaxOpenConns = cmp.Or(pool.MaxOpenConns, 25)
		pool.MaxIdleConns = cmp.Or(pool.MaxIdleConns, 10)
		pool.ConnMaxLifetime = cmp.Or(pool.ConnMaxLifetime, 30*time.Minute)
		pool.ConnMaxIdleTime = cmp.Or(pool.ConnMaxIdleTime, 5*time.Minute)
	}
	d, err := db.Open(db.Config{URL: url, MaxConnections: pool.MaxOpenConns, MaxLifetime: pool.ConnMaxLifetime, IdleTimeout: pool.ConnMaxIdleTime}, drivers...)
	if err != nil {
		return nil, err
	}
	if pool.MaxIdleConns > 0 {
		d.Pool().SetMaxIdleConns(pool.MaxIdleConns)
	}
	return d, nil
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
