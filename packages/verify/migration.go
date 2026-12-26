package verify

import (
	"context"

	"go.laravel.com/db"
)

// TokensTable defines the verification_tokens table for application migrations.
func TokensTable(t *db.Blueprint) {
	t.Charset("utf8mb4")
	t.Collation("utf8mb4_bin")
	t.String("id").Length(64).Primary()
	t.String("purpose").Length(64)
	t.String("subject").Length(254)
	t.String("token_hash").Length(128).Unique()
	t.Integer("attempts").Default(0)
	t.Integer("max_attempts").Default(1)
	t.BigInteger("created_at")
	t.BigInteger("expires_at").Index()
	t.BigInteger("used_at").Nullable()
	t.Index("purpose", "subject", "created_at")
}

func Migration() db.Migration {
	return db.Migration{Name: "005_verification_tokens", Run: func(ctx context.Context) error {
		return db.From(ctx).Schema().Create(ctx, "verification_tokens", TokensTable)
	}}
}
