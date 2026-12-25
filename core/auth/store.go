package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/alexedwards/scs/v2"
)

// SQLStore shares the caller's pool and stores expiry in Unix nanoseconds.
type SQLStore struct{ pool *sql.DB }

var _ scs.CtxStore = (*SQLStore)(nil)

// NewSQLStore initializes the sessions table. Use "sqlite" or "postgres".
func NewSQLStore(ctx context.Context, pool *sql.DB, dialect string) (*SQLStore, error) {
	var binary string
	switch dialect {
	case "sqlite":
		binary = "BLOB"
	case "postgres", "postgresql":
		binary = "BYTEA"
	default:
		return nil, fmt.Errorf("unsupported session dialect %q", dialect)
	}
	if _, err := pool.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS sessions (token TEXT PRIMARY KEY, data "+binary+" NOT NULL, expiry BIGINT NOT NULL)"); err != nil {
		return nil, err
	}
	if _, err := pool.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS sessions_expiry ON sessions(expiry)"); err != nil {
		return nil, err
	}
	return &SQLStore{pool}, nil
}

func (s *SQLStore) Find(token string) ([]byte, bool, error) {
	return s.FindCtx(context.Background(), token)
}
func (s *SQLStore) FindCtx(ctx context.Context, token string) ([]byte, bool, error) {
	var b []byte
	err := s.pool.QueryRowContext(ctx, "SELECT data FROM sessions WHERE token=$1 AND expiry>$2", token, time.Now().UnixNano()).Scan(&b)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	return b, err == nil, err
}
func (s *SQLStore) Commit(token string, data []byte, expiry time.Time) error {
	return s.CommitCtx(context.Background(), token, data, expiry)
}
func (s *SQLStore) CommitCtx(ctx context.Context, token string, data []byte, expiry time.Time) error {
	_, err := s.pool.ExecContext(ctx, `INSERT INTO sessions(token,data,expiry) VALUES ($1,$2,$3)
 ON CONFLICT(token) DO UPDATE SET data=excluded.data,expiry=excluded.expiry`, token, data, expiry.UnixNano())
	return err
}
func (s *SQLStore) Delete(token string) error { return s.DeleteCtx(context.Background(), token) }
func (s *SQLStore) DeleteCtx(ctx context.Context, token string) error {
	_, err := s.pool.ExecContext(ctx, "DELETE FROM sessions WHERE token=$1", token)
	return err
}
func (s *SQLStore) Cleanup(ctx context.Context) error {
	_, err := s.pool.ExecContext(ctx, "DELETE FROM sessions WHERE expiry<=$1", time.Now().UnixNano())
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
