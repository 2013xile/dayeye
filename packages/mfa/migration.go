package mfa

import (
	"context"

	"go.laravel.com/db"
)

func FactorsTable(t *db.Blueprint) {
	t.Charset("utf8mb4")
	t.Collation("utf8mb4_bin")
	t.String("subject_id").Length(128)
	t.String("kind").Length(32).Default("totp")
	t.Binary("secret_ciphertext")
	t.Integer("enabled").Default(0)
	t.BigInteger("last_step").Default(0)
	t.Text("recovery_hashes").Nullable()
	t.BigInteger("created_at")
	t.BigInteger("updated_at")
	t.Primary("subject_id", "kind")
}

func Migration() db.Migration {
	return db.Migration{Name: "006_mfa_factors", Run: func(ctx context.Context) error {
		return db.From(ctx).Schema().Create(ctx, "mfa_factors", FactorsTable)
	}}
}
