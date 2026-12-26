package sso

import (
	"context"

	"go.laravel.com/db"
)

// IdentitiesTable binds each issuer and subject pair to one local user.
func IdentitiesTable(t *db.Blueprint) {
	t.Charset("utf8mb4")
	t.Collation("utf8mb4_bin")
	t.String("provider").Length(384)
	t.String("subject").Length(255)
	t.String("user_id").Length(64).References("users", "id")
	t.Unique("provider", "subject")
}

// Migration follows the users table migration in a Dayeye application.
func Migration() db.Migration {
	return db.Migration{Name: "004_identities", Run: func(ctx context.Context) error {
		return db.From(ctx).Schema().Create(ctx, "user_identities", IdentitiesTable)
	}}
}
