// Package verify issues and consumes single-use links and numeric codes.
package verify

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/db"
)

var (
	ErrInvalid         = errors.New("invalid or expired token")
	ErrCooldown        = errors.New("verification cooldown active")
	ErrTooManyAttempts = errors.New("too many verification attempts")
)

type Store struct {
	d      *db.DB
	otpKey []byte
	now    func() time.Time
}

type Option func(*Store)

// WithOTPKey uses HMAC-SHA-256 instead of SHA-256 for codes. Share a random
// key across processes and keep it outside the token database.
func WithOTPKey(key []byte) Option {
	return func(s *Store) { s.otpKey = append([]byte(nil), key...) }
}

// NewStore uses an existing pool. Run Migration before issuing tokens.
func NewStore(d *db.DB, opts ...Option) *Store {
	s := &Store{d: d, now: time.Now}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func digest(v string) string {
	sum := sha256.Sum256([]byte(v))
	return hex.EncodeToString(sum[:])
}

func scope(purpose, subject string) string {
	return digest(purpose + "\x00" + subject)
}

func valid(v string, limit int) bool {
	return v != "" && strings.TrimSpace(v) == v && !strings.ContainsRune(v, 0) && utf8.ValidString(v) && utf8.RuneCountInString(v) <= limit
}

func (s *Store) otpHash(id, code string) string {
	data := id + ":" + code
	if len(s.otpKey) == 0 {
		return "otp:" + digest(data)
	}
	mac := hmac.New(sha256.New, s.otpKey)
	mac.Write([]byte(data))
	return "otp:" + hex.EncodeToString(mac.Sum(nil))
}

// IssueLink returns a URL-safe secret once. A new issue replaces any link or
// code for the same purpose and subject.
func (s *Store) IssueLink(ctx context.Context, purpose, subject string, ttl, cooldown time.Duration) (string, error) {
	token := rand.Text() + rand.Text()
	return s.issue(ctx, purpose, subject, token, digest(token), ttl, cooldown, 1)
}

// IssueOTP returns a zero-padded decimal code. Zero digits selects six.
func (s *Store) IssueOTP(ctx context.Context, purpose, subject string, digits int, ttl, cooldown time.Duration, maxAttempts int) (string, error) {
	if digits == 0 {
		digits = 6
	}
	if digits < 1 || digits > 18 {
		return "", ErrInvalid
	}
	n, err := rand.Int(rand.Reader, new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(digits)), nil))
	if err != nil {
		return "", err
	}
	code := fmt.Sprintf("%0*d", digits, n.Int64())
	return s.issue(ctx, purpose, subject, code, s.otpHash(scope(purpose, subject), code), ttl, cooldown, maxAttempts)
}

func (s *Store) issue(ctx context.Context, purpose, subject, plain, hash string, ttl, cooldown time.Duration, limit int) (string, error) {
	if !valid(purpose, 64) || !valid(subject, 254) || ttl <= 0 || cooldown < 0 || limit < 1 || limit > math.MaxInt32 {
		return "", ErrInvalid
	}
	id := scope(purpose, subject)
	return db.TransactionValue(s.d.Within(ctx).Context(ctx), func(ctx context.Context) (string, error) {
		// Lock a stable row even on concurrent first issuance. The placeholder
		// never commits. Replacing the row's digest supersedes the old secret.
		_, err := db.Table("verification_tokens").Upsert(ctx, []db.Values{{
			"id": id, "purpose": purpose, "subject": subject, "token_hash": "pending:" + id,
			"created_at": 0, "expires_at": 0,
		}}, []string{"id"}, []string{"id"})
		if err != nil {
			return "", err
		}
		now := s.now()
		expires := now.Add(ttl).UnixNano()
		if expires <= now.UnixNano() {
			return "", ErrInvalid
		}
		res, err := db.Exec(ctx, `UPDATE verification_tokens SET token_hash=?, attempts=0, max_attempts=?,
			created_at=?, expires_at=?, used_at=NULL WHERE id=? AND created_at<=?`,
			hash, limit, now.UnixNano(), expires, id, now.Add(-cooldown).UnixNano())
		if err != nil {
			return "", err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return "", err
		}
		if n == 0 {
			return "", ErrCooldown
		}
		return plain, nil
	})
}

// ConsumeLink joins the caller's transaction on this pool, if present.
func (s *Store) ConsumeLink(ctx context.Context, purpose, plainToken string) (string, error) {
	if !valid(purpose, 64) {
		return "", ErrInvalid
	}
	hash := digest(plainToken)
	return db.TransactionValue(s.d.Within(ctx).Context(ctx), func(ctx context.Context) (string, error) {
		now := s.now().UnixNano()
		res, err := db.Exec(ctx, `UPDATE verification_tokens SET used_at=?
			WHERE token_hash=? AND purpose=? AND used_at IS NULL AND expires_at>?`, now, hash, purpose, now)
		if err != nil {
			return "", err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return "", err
		}
		if n == 0 {
			return "", ErrInvalid
		}
		return db.SelectOne[string](ctx, "SELECT subject FROM verification_tokens WHERE token_hash=?", hash)
	})
}

// VerifyOTP consumes a matching code. The last failed attempt locks the code
// and returns ErrTooManyAttempts. Later attempts return ErrInvalid.
func (s *Store) VerifyOTP(ctx context.Context, purpose, subject, code string) error {
	if !valid(purpose, 64) || !valid(subject, 254) {
		return ErrInvalid
	}
	id := scope(purpose, subject)
	hash := s.otpHash(id, code)
	var result error
	err := db.Transaction(s.d.Within(ctx).Context(ctx), func(ctx context.Context) error {
		// Take the write lock before reading, including on SQLite. A failed
		// check must commit its attempt even though VerifyOTP returns an error.
		now := s.now().UnixNano()
		res, err := db.Exec(ctx, `UPDATE verification_tokens SET attempts=attempts+1
			WHERE id=? AND token_hash LIKE 'otp:%' AND used_at IS NULL AND expires_at>? AND attempts<max_attempts`, id, now)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrInvalid
		}
		row, err := db.SelectOne[struct {
			Hash     string `db:"token_hash"`
			Attempts int
			Limit    int `db:"max_attempts"`
		}](ctx, "SELECT token_hash, attempts, max_attempts FROM verification_tokens WHERE id=?", id)
		if err != nil {
			return err
		}
		if subtle.ConstantTimeCompare([]byte(hash), []byte(row.Hash)) != 1 {
			if row.Attempts < row.Limit {
				result = ErrInvalid
				return nil
			}
			result = ErrTooManyAttempts
		}
		_, err = db.Exec(ctx, "UPDATE verification_tokens SET used_at=? WHERE id=?", now, id)
		return err
	})
	if err != nil {
		return err
	}
	return result
}

// Cleanup forgets expired and spent tokens, including their cooldown history.
func (s *Store) Cleanup(ctx context.Context) error {
	_, err := s.d.Within(ctx).Exec(ctx, "DELETE FROM verification_tokens WHERE expires_at<=? OR used_at IS NOT NULL", s.now().UnixNano())
	return err
}
