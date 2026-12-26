package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/alexedwards/scs/v2"
	"go.laravel.com/db"
)

// SQLStore shares the caller's pool and stores expiry in Unix nanoseconds.
type SQLStore struct{ d *db.DB }

var _ scs.CtxStore = (*SQLStore)(nil)

// SessionTable is shared by versioned migrations and standalone stores.
func SessionTable(t *db.Blueprint) {
	t.Charset("utf8mb4")
	t.Collation("utf8mb4_bin")
	t.String("token").Length(128).Primary()
	t.Binary("data")
	t.BigInteger("expiry")
	t.Index("expiry").Name("sessions_expiry")
}

// NewSessionStore shares the caller's connection and initializes missing storage.
func NewSessionStore(ctx context.Context, d *db.DB) (*SQLStore, error) {
	exists, err := d.Schema().HasTable(ctx, "sessions")
	if err != nil {
		return nil, err
	}
	if !exists {
		err = d.Schema().Create(ctx, "sessions", SessionTable)
		if err != nil {
			return nil, err
		}
	}
	return &SQLStore{d}, nil
}

// NewSQLStore keeps the original database/sql API for callers with an existing pool.
func NewSQLStore(ctx context.Context, pool *sql.DB, dialect string) (*SQLStore, error) {
	kind := map[string]db.Dialect{"sqlite": db.SQLite, "postgres": db.Postgres, "postgresql": db.Postgres, "mysql": db.MySQL}[dialect]
	if kind == 0 || pool == nil {
		return nil, fmt.Errorf("invalid session pool or dialect %q", dialect)
	}
	d, err := db.Open(db.Config{URL: "sessions:"}, poolDriver{pool, kind})
	if err != nil {
		return nil, err
	}
	return NewSessionStore(ctx, d)
}

type poolDriver struct {
	pool *sql.DB
	kind db.Dialect
}

func (poolDriver) Schemes() []string                             { return []string{"sessions"} }
func (p poolDriver) Open(db.Config) (*sql.DB, db.Dialect, error) { return p.pool, p.kind, nil }
func (poolDriver) Failure(error) db.Failure                      { return 0 }
func (poolDriver) Code(error) string                             { return "" }

func (s *SQLStore) Find(token string) ([]byte, bool, error) {
	return s.FindCtx(context.Background(), token)
}
func (s *SQLStore) FindCtx(ctx context.Context, token string) ([]byte, bool, error) {
	b, err := s.d.SelectOne[[]byte](ctx, "SELECT data FROM sessions WHERE token=? AND expiry>?", token, time.Now().UnixNano())
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	return b, err == nil, err
}
func (s *SQLStore) Commit(token string, data []byte, expiry time.Time) error {
	return s.CommitCtx(context.Background(), token, data, expiry)
}
func (s *SQLStore) CommitCtx(ctx context.Context, token string, data []byte, expiry time.Time) error {
	_, err := db.Table("sessions").On(s.d).Upsert(ctx, []db.Values{{"token": token, "data": data, "expiry": expiry.UnixNano()}}, []string{"token"}, []string{"data", "expiry"})
	return err
}
func (s *SQLStore) Delete(token string) error { return s.DeleteCtx(context.Background(), token) }
func (s *SQLStore) DeleteCtx(ctx context.Context, token string) error {
	_, err := s.d.Exec(ctx, "DELETE FROM sessions WHERE token=?", token)
	return err
}
func (s *SQLStore) Cleanup(ctx context.Context) error {
	_, err := s.d.Exec(ctx, "DELETE FROM sessions WHERE expiry<=?", time.Now().UnixNano())
	return err
}

// RunCleanup blocks until cancellation or a database error. Run it once per
// store with the application's lifetime context.
func (s *SQLStore) RunCleanup(ctx context.Context, interval time.Duration) error {
	if interval <= 0 {
		return errors.New("cleanup interval must be positive")
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := s.Cleanup(ctx); err != nil {
				return err
			}
		}
	}
}
