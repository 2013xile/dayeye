package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createCRM(ctx context.Context) error {
	d := db.From(ctx)
	if err := d.Schema().Create(ctx, "demo_marker", func(t *db.Blueprint) { t.Integer("singleton").Primary() }); err != nil {
		return err
	}
	if err := d.Schema().Create(ctx, "customers", func(t *db.Blueprint) {
		identifiers(t)
		t.String("id").Length(64).Primary()
		t.Text("name")
		t.String("owner_id").Length(64).References("users", "id")
		t.Text("stage")
		t.String("next_follow_up_on").Length(10).Nullable()
		t.Integer("version")
		t.Text("created_at")
		t.Text("updated_at")
		t.Index("owner_id", "next_follow_up_on", "id").Name("customer_queue")
	}); err != nil {
		return err
	}
	if err := d.Schema().Create(ctx, "follow_ups", func(t *db.Blueprint) {
		identifiers(t)
		t.String("id").Length(64).Primary()
		t.String("customer_id").Length(64).References("customers", "id")
		t.String("actor_id").Length(64).References("users", "id")
		t.Text("note")
		t.Text("stage")
		t.String("next_follow_up_on").Length(10).Nullable()
		t.String("created_at").Length(40)
		t.Index("customer_id", "created_at", "id").Name("history")
	}); err != nil {
		return err
	}
	return d.Schema().Create(ctx, "audit_events", func(t *db.Blueprint) {
		identifiers(t)
		t.String("id").Length(64).Primary()
		t.String("actor_id").Length(64).References("users", "id")
		t.Text("action")
		t.Text("target_id")
		t.Integer("version")
		t.Text("summary")
		t.Text("created_at")
	})
}
