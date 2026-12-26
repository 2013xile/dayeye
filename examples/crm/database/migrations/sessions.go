package migrations

import (
	"context"

	"github.com/2013xile/dayeye/core/auth"
	"go.laravel.com/db"
)

func createSessions(ctx context.Context) error {
	return db.From(ctx).Schema().Create(ctx, "sessions", auth.SessionTable)
}
