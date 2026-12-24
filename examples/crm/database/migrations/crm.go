package migrations

import (
	"context"
	"go.laravel.com/db"
)

func init() {
	All = append(All, db.Migration{Name: "002_crm", Run: func(ctx context.Context) error {
		for _, query := range []string{
			"CREATE TABLE demo_marker (singleton INTEGER PRIMARY KEY)",
			"CREATE TABLE customers (id TEXT PRIMARY KEY,name TEXT NOT NULL, owner_id TEXT NOT NULL REFERENCES users(id),stage TEXT NOT NULL,next_follow_up_on TEXT,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL)",
			"CREATE INDEX customer_queue ON customers(owner_id,next_follow_up_on,id)",
			"CREATE TABLE follow_ups (id TEXT PRIMARY KEY,customer_id TEXT NOT NULL REFERENCES customers(id),actor_id TEXT NOT NULL REFERENCES users(id),note TEXT NOT NULL,stage TEXT NOT NULL,next_follow_up_on TEXT,created_at TEXT NOT NULL)",
			"CREATE INDEX history ON follow_ups(customer_id,created_at,id)",
			"CREATE TABLE audit_events(id TEXT PRIMARY KEY,actor_id TEXT NOT NULL REFERENCES users(id),action TEXT NOT NULL,target_id TEXT NOT NULL,version INTEGER NOT NULL,summary TEXT NOT NULL,created_at TEXT NOT NULL)",
		} {
			if _, err := db.Exec(ctx, query); err != nil {
				return err
			}
		}
		return nil
	}})
}
