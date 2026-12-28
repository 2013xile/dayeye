package token

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/db"
)

var validPrefix = regexp.MustCompile("^[a-z0-9_]{2,16}_$")

type Store struct {
	d        *db.DB
	prefix   string
	interval time.Duration
	now      func() time.Time
}

type Option func(*Store)

func WithDefaultPrefix(prefix string) Option {
	return func(s *Store) { s.prefix = prefix }
}

// WithLastUsedInterval sets the minimum time between writes. Nonpositive values update on every verification.
func WithLastUsedInterval(d time.Duration) Option {
	return func(s *Store) { s.interval = d }
}

func WithNow(fn func() time.Time) Option {
	return func(s *Store) { s.now = fn }
}

// NewStore shares an existing pool. Apply Migration before issuing tokens.
func NewStore(d *db.DB, opts ...Option) (*Store, error) {
	s := &Store{d: d, prefix: DefaultPrefix, interval: DefaultLastUsedInterval, now: time.Now}
	for _, opt := range opts {
		if opt == nil {
			return nil, ErrInvalid
		}
		opt(s)
	}
	if d == nil || s.now == nil || !validPrefix.MatchString(s.prefix) {
		return nil, ErrInvalid
	}
	return s, nil
}

func valid(v string, limit int) bool {
	return v != "" && strings.TrimSpace(v) == v && !strings.ContainsRune(v, 0) &&
		utf8.ValidString(v) && utf8.RuneCountInString(v) <= limit
}

func validOwner(ownerType, ownerID string) bool {
	return valid(ownerType, 32) && valid(ownerID, 128)
}

func digest(plaintext string) string {
	sum := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(sum[:])
}

func normalizeScopes(input []string) ([]string, error) {
	scopes := make([]string, 0, len(input))
	seen := make(map[string]bool)
	for _, scope := range input {
		scope = strings.TrimSpace(scope)
		if scope == "" || seen[scope] {
			continue
		}
		if !valid(scope, 255) {
			return nil, ErrInvalid
		}
		seen[scope] = true
		scopes = append(scopes, scope)
	}
	return scopes, nil
}

// Create stores a SHA-256 digest and returns the plaintext once.
func (s *Store) Create(ctx context.Context, in CreateInput) (CreatedToken, error) {
	if in.Prefix == "" {
		in.Prefix = s.prefix
	}
	in.Name = strings.TrimSpace(in.Name)
	if !validOwner(in.OwnerType, in.OwnerID) || !valid(in.Name, 255) ||
		(in.CreatedBy != "" && !valid(in.CreatedBy, 128)) || !validPrefix.MatchString(in.Prefix) {
		return CreatedToken{}, ErrInvalid
	}
	now := s.now().Unix()
	var expires *int64
	if in.ExpiresAt != nil {
		at := in.ExpiresAt.Unix()
		if at <= now {
			return CreatedToken{}, ErrInvalid
		}
		expires = &at
	}
	scopes, err := normalizeScopes(in.Scopes)
	if err != nil {
		return CreatedToken{}, err
	}
	raw, err := json.Marshal(scopes)
	if err != nil || len(raw) > 65535 { // MySQL TEXT is limited to 65535 bytes.
		return CreatedToken{}, ErrInvalid
	}

	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return CreatedToken{}, err
	}
	plain := in.Prefix + base64.RawURLEncoding.EncodeToString(secret[:])
	t := Token{
		ID: "tok_" + rand.Text(), OwnerType: in.OwnerType, OwnerID: in.OwnerID,
		CreatedBy: in.CreatedBy, Name: in.Name, Prefix: in.Prefix, Last4: plain[len(plain)-4:],
		Scopes: scopes, ExpiresAt: timestamp(expires), CreatedAt: time.Unix(now, 0).UTC(),
	}
	_, err = s.d.Within(ctx).Exec(ctx, `INSERT INTO api_tokens
		(id,owner_type,owner_id,created_by,name,prefix,last4,token_hash,scopes,expires_at,created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)`, t.ID, t.OwnerType, t.OwnerID, t.CreatedBy, t.Name,
		t.Prefix, t.Last4, digest(plain), string(raw), expires, now)
	if err != nil {
		return CreatedToken{}, err
	}
	return CreatedToken{Token: t, Plaintext: plain}, nil
}

const columns = "id,owner_type,owner_id,created_by,name,prefix,last4,scopes,expires_at,last_used_at,revoked_at,created_at"

type tokenRow struct {
	Token
	Scopes                           string
	ExpiresAt, LastUsedAt, RevokedAt *int64
	CreatedAt                        int64
}

func timestamp(sec *int64) *time.Time {
	if sec == nil {
		return nil
	}
	at := time.Unix(*sec, 0).UTC()
	return &at
}

func (r tokenRow) decode() (Token, error) {
	t := r.Token
	if err := json.Unmarshal([]byte(r.Scopes), &t.Scopes); err != nil || t.Scopes == nil {
		return Token{}, ErrInvalid
	}
	t.CreatedAt = time.Unix(r.CreatedAt, 0).UTC()
	t.ExpiresAt = timestamp(r.ExpiresAt)
	t.LastUsedAt = timestamp(r.LastUsedAt)
	t.RevokedAt = timestamp(r.RevokedAt)
	return t, nil
}

func (s *Store) lookup(ctx context.Context, hash string) (Token, error) {
	row, err := s.d.Within(ctx).SelectOne[struct {
		tokenRow
		TokenHash string
	}](ctx, "SELECT "+columns+",token_hash FROM api_tokens WHERE token_hash=?", hash)
	if db.IsNotFound(err) {
		return Token{}, ErrNotFound
	}
	if err != nil {
		return Token{}, err
	}
	if subtle.ConstantTimeCompare([]byte(hash), []byte(row.TokenHash)) != 1 {
		return Token{}, ErrNotFound
	}
	if row.RevokedAt != nil {
		return Token{}, ErrRevoked
	}
	return row.decode()
}

// Verify checks a bearer credential without exposing the stored digest.
func (s *Store) Verify(ctx context.Context, plaintext string) (Token, error) {
	hash := digest(plaintext)
	t, err := s.lookup(ctx, hash)
	if err != nil {
		return Token{}, err
	}
	now := s.now().UTC().Truncate(time.Second)
	if t.ExpiresAt != nil && !now.Before(*t.ExpiresAt) {
		return Token{}, ErrExpired
	}
	if t.LastUsedAt != nil && s.interval > 0 && now.Sub(*t.LastUsedAt) < s.interval {
		return t, nil
	}

	// Recheck the interval and revocation in case another request won the race.
	cutoff := now.Add(-max(s.interval, 0)).Unix()
	res, err := s.d.Within(ctx).Exec(ctx, `UPDATE api_tokens SET last_used_at=?
		WHERE id=? AND revoked_at IS NULL AND (last_used_at IS NULL OR last_used_at<=?)`,
		now.Unix(), t.ID, cutoff)
	if err != nil {
		return Token{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return Token{}, err
	}
	if n == 0 {
		return s.lookup(ctx, hash)
	}
	t.LastUsedAt = &now
	return t, nil
}

// List returns one owner's newest tokens, including expired tokens.
func (s *Store) List(ctx context.Context, f Filter) ([]Token, error) {
	if !validOwner(f.OwnerType, f.OwnerID) {
		return nil, ErrInvalid
	}
	query := "SELECT " + columns + " FROM api_tokens WHERE owner_type=? AND owner_id=?"
	if !f.IncludeRevoked {
		query += " AND revoked_at IS NULL"
	}
	if f.Limit <= 0 {
		f.Limit = 50
	}
	rows, err := s.d.Within(ctx).Select[tokenRow](ctx, query+" ORDER BY created_at DESC, id DESC LIMIT ?",
		f.OwnerType, f.OwnerID, min(f.Limit, 500))
	if err != nil {
		return nil, err
	}
	tokens := make([]Token, 0, len(rows))
	for _, row := range rows {
		t, err := row.decode()
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, t)
	}
	return tokens, nil
}

// Revoke returns ErrNotFound for missing, already revoked or differently owned tokens.
func (s *Store) Revoke(ctx context.Context, ownerType, ownerID, tokenID string) error {
	if !validOwner(ownerType, ownerID) || !valid(tokenID, 64) {
		return ErrInvalid
	}
	res, err := s.d.Within(ctx).Exec(ctx, `UPDATE api_tokens SET revoked_at=?
		WHERE id=? AND owner_type=? AND owner_id=? AND revoked_at IS NULL`,
		s.now().Unix(), tokenID, ownerType, ownerID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}

// RevokeByOwner revokes active tokens owned by the subject, regardless of creator.
func (s *Store) RevokeByOwner(ctx context.Context, ownerType, ownerID string) (int64, error) {
	if !validOwner(ownerType, ownerID) {
		return 0, ErrInvalid
	}
	now := s.now().Unix()
	res, err := s.d.Within(ctx).Exec(ctx, `UPDATE api_tokens SET revoked_at=?
		WHERE owner_type=? AND owner_id=? AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at>?)`,
		now, ownerType, ownerID, now)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// Prune permanently deletes tokens revoked or expired strictly before the cutoff.
func (s *Store) Prune(ctx context.Context, before time.Time) (int64, error) {
	cutoff := before.Unix()
	if before.Nanosecond() != 0 {
		cutoff++
	}
	res, err := s.d.Within(ctx).Exec(ctx, "DELETE FROM api_tokens WHERE revoked_at<? OR expires_at<?", cutoff, cutoff)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
