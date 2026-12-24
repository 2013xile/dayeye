package server

import (
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
)

func Open(url string) (*db.DB, error) {
	return db.Open(db.Config{URL: url}, sqlite.Driver, postgres.Driver)
}
