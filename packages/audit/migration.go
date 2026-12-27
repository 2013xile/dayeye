package audit

import (
	"context"

	"go.laravel.com/db"
)

// LogsTable defines audit_logs for applications with their own migration sequence.
func LogsTable(t *db.Blueprint) {
	t.Charset("utf8mb4")
	t.Collation("utf8mb4_bin")
	t.ID()
	t.String("occurred_at").Length(40).Index()
	t.String("actor_type").Length(32)
	t.String("actor_id").Length(128)
	t.String("actor_name").Length(255)
	t.String("action").Length(96)
	t.String("target_type").Length(64)
	t.String("target_id").Length(128)
	t.String("target_name").Length(255)
	t.String("outcome").Length(32)
	t.String("request_id").Length(128)
	t.String("ip").Length(64)
	t.Text("metadata").Nullable()
	t.Index("actor_id", "id")
	t.Index("action", "id")
	t.Index("target_type", "target_id", "id")
}

func Migration() db.Migration {
	return db.Migration{Name: "007_audit_logs", Run: func(ctx context.Context) error {
		return db.From(ctx).Schema().Create(ctx, "audit_logs", LogsTable)
	}}
}
