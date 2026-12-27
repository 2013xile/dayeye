// Package mfa provides shared encryption, recovery codes and factor storage schema.
package mfa

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"strings"
)

var ErrInvalid = errors.New("invalid MFA input or factor state")

// NewAEAD creates an AES-256-GCM cipher that stores a random nonce with each ciphertext.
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
