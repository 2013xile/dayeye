package migrations

import (
	"context"
	"go.laravel.com/db"
)

func init() {
	All = append(All, db.Migration{Name: "003_sessions", Run: func(ctx context.Context) error {
		binary := "BLOB"
		if db.From(ctx).Dialect() == db.Postgres {
			binary = "BYTEA"
		}
		_, err := db.Exec(ctx, "CREATE TABLE sessions(token TEXT PRIMARY KEY,data "+binary+" NOT NULL,expiry BIGINT NOT NULL)")
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx, "CREATE INDEX sessions_expiry ON sessions(expiry)")
		return err
	}})
}
