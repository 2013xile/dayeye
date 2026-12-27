package mfa

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/db"
)

type Store struct {
	d      *db.DB
	aead   cipher.AEAD
	issuer string
	now    func() time.Time
}

type Setup struct {
	Secret string `json:"secret"`
	URI    string `json:"otpauthUrl"`
	QRSvg  string `json:"qrSvg"`
}

type Status struct {
	Enabled           bool
	RecoveryRemaining int
}

func NewAEAD(key []byte) (cipher.AEAD, error) {
	if len(key) != 32 {
		return nil, ErrInvalid
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

// NewStore requires an existing pool and a persistent AES-256-GCM key.
func NewStore(d *db.DB, aead cipher.AEAD, issuer string) (*Store, error) {
	if d == nil || aead == nil || strings.TrimSpace(issuer) == "" {
		return nil, ErrInvalid
	}
	return &Store{d, aead, issuer, time.Now}, nil
}

func valid(id string) bool {
	return id != "" && strings.TrimSpace(id) == id && !strings.ContainsRune(id, 0) && utf8.ValidString(id) && utf8.RuneCountInString(id) <= 128
}

// BeginSetup may rotate a pending secret, never an enabled factor.
func (s *Store) BeginSetup(ctx context.Context, id, account string) (Setup, error) {
	if !valid(id) || strings.TrimSpace(account) == "" {
		return Setup{}, ErrInvalid
	}
	secret, err := GenerateSecret()
	if err != nil {
		return Setup{}, err
	}
	uri := URI(s.issuer, account, secret)
	svg, err := QRSvg(uri)
	if err != nil {
		return Setup{}, err
	}
	nonce := make([]byte, s.aead.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return Setup{}, err
	}
	blob := s.aead.Seal(nonce, nonce, []byte(secret), []byte("mfa:"+id))
	now := s.now().Unix()
	err = db.Transaction(s.d.Within(ctx).Context(ctx), func(ctx context.Context) error {
		_, err := db.Table("mfa_factors").Upsert(ctx, []db.Values{{
			"subject_id": id, "secret_ciphertext": []byte{0}, "created_at": now, "updated_at": now,
		}}, []string{"subject_id"}, []string{"subject_id"})
		if err != nil {
			return err
		}
		res, err := db.Exec(ctx, "UPDATE mfa_factors SET secret_ciphertext=?,updated_at=? WHERE subject_id=? AND enabled=0", blob, now, id)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err == nil && n != 1 {
			return ErrInvalid
		}
		return err
	})
	if err != nil {
		return Setup{}, err
	}
	return Setup{secret, uri, svg}, nil
}

type factor struct {
	Blob    []byte `db:"secret_ciphertext"`
	Enabled int
	Step    int64  `db:"last_step"`
	Hashes  string `db:"recovery_hashes"`
}

func (s *Store) load(ctx context.Context, id string) (factor, error) {
	if !valid(id) {
		return factor{}, ErrInvalid
	}
	rows, err := s.d.Within(ctx).Select[factor](ctx, "SELECT secret_ciphertext,enabled,last_step,COALESCE(recovery_hashes,'') AS recovery_hashes FROM mfa_factors WHERE subject_id=?", id)
	if err != nil || len(rows) == 0 {
		return factor{}, err
	}
	return rows[0], nil
}

func (s *Store) check(id, code string, f factor) (int64, bool, error) {
	n := s.aead.NonceSize()
	if len(f.Blob) < n+s.aead.Overhead() {
		return 0, false, ErrInvalid
	}
	plain, err := s.aead.Open(nil, f.Blob[:n], f.Blob[n:], []byte("mfa:"+id))
	if err != nil {
		return 0, false, err
	}
	step, ok := VerifyTOTP(string(plain), code, s.now(), f.Step)
	return step, ok, nil
}

func (s *Store) ConfirmSetup(ctx context.Context, id, code string) ([]string, error) {
	f, err := s.load(ctx, id)
	if err != nil {
		return nil, err
	}
	if f.Enabled != 0 || len(f.Blob) == 0 {
		return nil, ErrInvalid
	}
	step, ok, err := s.check(id, code, f)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrInvalid
	}
	plain, hashes, err := GenerateRecoveryCodes(0)
	if err != nil {
		return nil, err
	}
	encoded, _ := json.Marshal(hashes)
	res, err := s.d.Within(ctx).Exec(ctx, `UPDATE mfa_factors SET enabled=1,last_step=?,recovery_hashes=?,updated_at=?
 WHERE subject_id=? AND enabled=0 AND secret_ciphertext=?`, step, string(encoded), s.now().Unix(), id, f.Blob)
	if err != nil {
		return nil, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n != 1 {
		return nil, ErrInvalid
	}
	return plain, nil
}

func (s *Store) Status(ctx context.Context, id string) (Status, error) {
	f, err := s.load(ctx, id)
	if err != nil || f.Enabled == 0 {
		return Status{}, err
	}
	var hashes []string
	if err = json.Unmarshal([]byte(f.Hashes), &hashes); err != nil {
		return Status{}, err
	}
	return Status{true, len(hashes)}, nil
}

// Verify compares the original ciphertext and counter or hash list on update.
// A concurrent replacement, replay or disable cannot spend a stale factor.
func (s *Store) Verify(ctx context.Context, id, code string) (string, bool, error) {
	f, err := s.load(ctx, id)
	if err != nil || f.Enabled == 0 {
		return "", false, err
	}
	method := "totp"
	query := `UPDATE mfa_factors SET last_step=?,updated_at=? WHERE subject_id=? AND secret_ciphertext=? AND enabled=1 AND last_step<?`
	var value, guard any
	if len(code) == 6 {
		step, ok, err := s.check(id, code, f)
		if err != nil || !ok {
			return "", false, err
		}
		value, guard = step, step
	} else {
		var hashes []string
		if err = json.Unmarshal([]byte(f.Hashes), &hashes); err != nil {
			return "", false, err
		}
		remaining, ok := ConsumeRecoveryCode(hashes, code)
		if !ok {
			return "", false, nil
		}
		encoded, _ := json.Marshal(remaining)
		method = "recovery"
		query = `UPDATE mfa_factors SET recovery_hashes=?,updated_at=? WHERE subject_id=? AND secret_ciphertext=? AND enabled=1 AND recovery_hashes=?`
		value, guard = string(encoded), f.Hashes
	}
	res, err := s.d.Within(ctx).Exec(ctx, query, value, s.now().Unix(), id, f.Blob, guard)
	if err != nil {
		return "", false, err
	}
	n, err := res.RowsAffected()
	if err != nil || n != 1 {
		return "", false, err
	}
	return method, true, nil
}

func (s *Store) Disable(ctx context.Context, id string) error {
	if !valid(id) {
		return ErrInvalid
	}
	_, err := s.d.Within(ctx).Exec(ctx, "DELETE FROM mfa_factors WHERE subject_id=?", id)
	return err
}
