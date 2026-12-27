package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "001_init", Run: createInit},
}
