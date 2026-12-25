package server

import (
	database "github.com/2013xile/dayeye/core/db"
	"go.laravel.com/db"
)

func Open(url string) (*db.DB, error) { return database.Open(url) }
