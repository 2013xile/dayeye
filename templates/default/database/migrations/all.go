package migrations

import (
	"context"
	"go.laravel.com/db"
)

var All = []db.Migration{{Name: "001_auth", Run: func(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE settings (singleton INTEGER PRIMARY KEY CHECK(singleton=1), app_name TEXT NOT NULL)`)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `CREATE TABLE users(id TEXT PRIMARY KEY, display_name TEXT NOT NULL, email TEXT UNIQUE NOT NULL, password_hash TEXT NOT NULL,role TEXT NOT NULL,team_id TEXT NOT NULL DEFAULT '')`)
	return err
}}}
