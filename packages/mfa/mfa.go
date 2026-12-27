// Package mfa provides TOTP enrollment and single-use recovery codes.
package mfa

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/skip2/go-qrcode"
)

var ErrInvalid = errors.New("invalid MFA input or factor state")
var encoding = base32.StdEncoding.WithPadding(base32.NoPadding)

func GenerateSecret() (string, error) {
	var key [20]byte
	if _, err := rand.Read(key[:]); err != nil {
		return "", err
	}
	return encoding.EncodeToString(key[:]), nil
}

func URI(issuer, account, secret string) string {
	q := url.Values{"issuer": {issuer}, "secret": {secret}, "algorithm": {"SHA1"}, "digits": {"6"}, "period": {"30"}}
	return "otpauth://totp/" + url.PathEscape(issuer) + ":" + url.PathEscape(account) + "?" + q.Encode()
}

func totp(key []byte, step int64) string {
	h := hmac.New(sha1.New, key)
	h.Write(binary.BigEndian.AppendUint64(nil, uint64(step)))
	sum := h.Sum(nil)
	value := binary.BigEndian.Uint32(sum[sum[len(sum)-1]&15:]) & 0x7fffffff
	return fmt.Sprintf("%06d", value%1000000)
}

// VerifyTOTP checks the entire skew window. Persist the returned step atomically.
func VerifyTOTP(secret, code string, now time.Time, lastStep int64) (step int64, ok bool) {
	key, err := encoding.DecodeString(secret)
	if err != nil || len(key) == 0 || len(code) != 6 || now.Unix() < 0 {
		return 0, false
	}
	current := now.Unix() / 30
	for i := current - 1; i <= current+1; i++ {
		if subtle.ConstantTimeCompare([]byte(totp(key, i)), []byte(code)) == 1 && i > lastStep && i >= 0 {
			step, ok = i, true
		}
	}
	return
}

func QRSvg(content string) (string, error) {
	qr, err := qrcode.New(content, qrcode.Medium)
	if err != nil {
		return "", err
	}
	grid := qr.Bitmap()
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges"><rect width="100%%" height="100%%" fill="white"/><path fill="black" d="`, len(grid), len(grid))
	for y, row := range grid {
		for x, dark := range row {
			if dark {
				fmt.Fprintf(&b, "M%d %dh1v1h-1z", x, y)
			}
		}
	}
	b.WriteString(`"/></svg>`)
	return b.String(), nil
}

func recoveryHash(salt []byte, code string) [32]byte {
	return sha256.Sum256(append(salt, code...))
}

// GenerateRecoveryCodes uses eight codes when n is zero.
func GenerateRecoveryCodes(n int) (plain, hashes []string, err error) {
	if n == 0 {
		n = 8
	}
	if n < 0 {
		return nil, nil, ErrInvalid
	}
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	seen := make(map[string]bool)
	for len(plain) < n {
		var buf [24]byte
		if _, err := rand.Read(buf[:]); err != nil {
			return nil, nil, err
		}
		for i := range 8 {
			buf[i] = alphabet[buf[i]&31]
		}
		code := string(buf[:4]) + "-" + string(buf[4:8])
		if seen[code] {
			continue
		}
		seen[code] = true
		salt := buf[8:]
		sum := recoveryHash(salt, code)
		plain = append(plain, code)
		hashes = append(hashes, hex.EncodeToString(salt)+":"+hex.EncodeToString(sum[:]))
	}
	return plain, hashes, nil
}

func ConsumeRecoveryCode(hashes []string, code string) (remaining []string, ok bool) {
	index := -1
	code = strings.ToUpper(strings.TrimSpace(code))
	for i, entry := range hashes {
		s, h, _ := strings.Cut(entry, ":")
		salt, e1 := hex.DecodeString(s)
		want, e2 := hex.DecodeString(h)
		if e1 != nil || e2 != nil || len(salt) != 16 {
			continue
		}
		got := recoveryHash(salt, code)
		index = subtle.ConstantTimeSelect(subtle.ConstantTimeCompare(got[:], want), i, index)
	}
	if index < 0 {
		return hashes, false
	}
	return append(hashes[:index:index], hashes[index+1:]...), true
}
