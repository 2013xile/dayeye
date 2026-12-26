package server

import (
	database "github.com/2013xile/dayeye/core/db"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
)

func Open(url string) (*db.DB, error) { return database.Open(url, sqlite.Driver) }
