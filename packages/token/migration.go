package token

import (
	"context"

	"go.laravel.com/db"
)

// TokensTable defines api_tokens for applications with their own migration sequence.
func TokensTable(t *db.Blueprint) {
	t.Charset("utf8mb4")
	t.Collation("utf8mb4_bin")
	t.String("id").Length(64).Primary()
	t.String("owner_type").Length(32)
	t.String("owner_id").Length(128)
	t.String("created_by").Length(128).Default("")
	t.String("name").Length(255)
	t.String("prefix").Length(17)
	t.String("last4").Length(4)
	t.String("token_hash").Length(64).Unique()
	t.Text("scopes")
	t.BigInteger("expires_at").Nullable().Index()
	t.BigInteger("last_used_at").Nullable()
	t.BigInteger("revoked_at").Nullable()
	t.BigInteger("created_at")
	t.Index("owner_type", "owner_id", "created_at")
}

func Migration() db.Migration {
	return db.Migration{Name: "008_api_tokens", Run: func(ctx context.Context) error {
		return db.From(ctx).Schema().Create(ctx, "api_tokens", TokensTable)
	}}
}
