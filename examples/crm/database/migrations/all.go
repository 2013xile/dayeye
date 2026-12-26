package migrations

import (
	"context"

	"go.laravel.com/db"
)

var All = []db.Migration{
	{Name: "001_auth", Run: createAuth},
	{Name: "002_crm", Run: createCRM},
	{Name: "003_sessions", Run: createSessions},
}

// MySQL otherwise inherits the database's potentially case-insensitive collation.
func identifiers(t *db.Blueprint) {
	t.Charset("utf8mb4")
	t.Collation("utf8mb4_bin")
}

func createAuth(ctx context.Context) error {
	d := db.From(ctx)
	if err := d.Schema().Create(ctx, "settings", func(t *db.Blueprint) {
		t.Integer("singleton").Primary()
		t.Check("settings_singleton", "singleton = 1")
		t.Text("app_name")
	}); err != nil {
		return err
	}
	return d.Schema().Create(ctx, "users", func(t *db.Blueprint) {
		identifiers(t)
		t.String("id").Length(64).Primary()
		t.Text("display_name")
		t.String("email").Length(254).Unique()
		t.Text("password_hash")
		t.Text("role")
		t.String("team_id").Length(128).Default("")
	})
}
