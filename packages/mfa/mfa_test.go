package mfa

import (
	"bytes"
	"errors"
	"regexp"
	"testing"
)

func TestNewAEAD(t *testing.T) {
	for _, size := range []int{0, 16, 24, 31, 33} {
		if _, err := NewAEAD(make([]byte, size)); !errors.Is(err, ErrInvalid) {
			t.Fatalf("key length %d: %v", size, err)
		}
	}
	aead, err := NewAEAD(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	plain, subject := []byte("secret"), []byte("admin:1")
	sealed := aead.Seal(nil, nil, plain, subject)
	if bytes.Equal(sealed, aead.Seal(nil, nil, plain, subject)) {
		t.Fatal("reused nonce")
	}
	if got, err := aead.Open(nil, nil, sealed, subject); err != nil || !bytes.Equal(got, plain) {
		t.Fatal("round trip", err)
	}
	if _, err := aead.Open(nil, nil, sealed, []byte("admin:2")); err == nil {
		t.Fatal("accepted a different subject")
	}
}

func TestRecovery(t *testing.T) {
	if _, _, err := GenerateRecoveryCodes(-1); !errors.Is(err, ErrInvalid) {
		t.Fatal("negative count")
	}
	plain, hashes, err := GenerateRecoveryCodes(0)
	if err != nil || len(plain) != 8 || len(hashes) != 8 {
		t.Fatal(err)
	}
	if _, ok := ConsumeRecoveryCode(append(hashes, "invalid"), "wrong"); ok {
		t.Fatal("invalid")
	}
	for _, code := range plain {
		if !regexp.MustCompile("^[A-HJ-NP-Z2-9]{4}-[A-HJ-NP-Z2-9]{4}$").MatchString(code) {
			t.Fatal("format")
		}
		remaining, ok := ConsumeRecoveryCode(hashes, code)
		if !ok || len(remaining) != len(hashes)-1 {
			t.Fatal("consume")
		}
		hashes = remaining
		if _, ok := ConsumeRecoveryCode(hashes, code); ok {
			t.Fatal("reuse")
		}
	}
}
