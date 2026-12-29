package server

import (
	database "github.com/2013xile/dayeye/core/db"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
)

func Open(url string) (*db.DB, error) { return OpenWithPool(url, database.PoolConfig{}) }

func OpenWithPool(url string, pool database.PoolConfig) (*db.DB, error) {
	return database.OpenWithPool(url, pool, sqlite.Driver)
}
