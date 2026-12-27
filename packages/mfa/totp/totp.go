// Package totp provides authenticator app enrollment and verification.
package totp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/skip2/go-qrcode"
)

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

func codeAtStep(key []byte, step int64) string {
	h := hmac.New(sha1.New, key)
	h.Write(binary.BigEndian.AppendUint64(nil, uint64(step)))
	sum := h.Sum(nil)
	value := binary.BigEndian.Uint32(sum[sum[len(sum)-1]&15:]) & 0x7fffffff
	return fmt.Sprintf("%06d", value%1000000)
}

// Verify checks the entire skew window. Persist the returned step atomically.
func Verify(secret, code string, now time.Time, lastStep int64) (step int64, ok bool) {
	key, err := encoding.DecodeString(secret)
	if err != nil || len(key) == 0 || len(code) != 6 || now.Unix() < 0 {
		return 0, false
	}
	current := now.Unix() / 30
	for i := current - 1; i <= current+1; i++ {
		if subtle.ConstantTimeCompare([]byte(codeAtStep(key, i)), []byte(code)) == 1 && i > lastStep && i >= 0 {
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
