// Package token issues and verifies owner-scoped API tokens.
package token

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"
)

const (
	OwnerUser    = "user"
	OwnerOrg     = "org"
	OwnerProject = "project"
	OwnerService = "service"

	DefaultPrefix           = "de_"
	DefaultLastUsedInterval = 5 * time.Minute
)

var (
	ErrInvalid  = errors.New("invalid API token input")
	ErrNotFound = errors.New("API token not found")
	ErrExpired  = errors.New("API token expired")
	ErrRevoked  = errors.New("API token revoked")
)

// Token is safe to display to the owner. Times are UTC with second precision.
type Token struct {
	ID         string     `json:"id"`
	OwnerType  string     `json:"ownerType"`
	OwnerID    string     `json:"ownerId"`
	CreatedBy  string     `json:"createdBy"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	Last4      string     `json:"last4"`
	Scopes     []string   `json:"scopes"`
	ExpiresAt  *time.Time `json:"expiresAt"`
	LastUsedAt *time.Time `json:"lastUsedAt"`
	RevokedAt  *time.Time `json:"revokedAt"`
	CreatedAt  time.Time  `json:"createdAt"`
}

// HasScope matches an explicit grant or the wildcard. Empty scopes grant nothing here.
func (t Token) HasScope(scope string) bool {
	return slices.Contains(t.Scopes, scope) || slices.Contains(t.Scopes, "*")
}

// Unrestricted reports an empty scope list. Callers decide whether to allow inheritance.
func (t Token) Unrestricted() bool { return len(t.Scopes) == 0 }

type CreateInput struct {
	OwnerType, OwnerID, CreatedBy, Name, Prefix string
	Scopes                                      []string
	ExpiresAt                                   *time.Time
}

// CreatedToken carries the secret only in the successful Create response.
type CreatedToken struct {
	Token     Token  `json:"token"`
	Plaintext string `json:"plaintext"`
}

// Filter requires both parts of the owner identity.
type Filter struct {
	OwnerType, OwnerID string
	IncludeRevoked     bool
	Limit              int
}

// BearerFromRequest accepts one nonempty bearer credential.
func BearerFromRequest(r *http.Request) (string, bool) {
	if r == nil || len(r.Header.Values("Authorization")) != 1 {
		return "", false
	}
	scheme, value, ok := strings.Cut(strings.TrimSpace(r.Header.Get("Authorization")), " ")
	value = strings.TrimSpace(value)
	if !ok || !strings.EqualFold(scheme, "Bearer") || value == "" || strings.ContainsAny(value, " \t\r\n,") {
		return "", false
	}
	return value, true
}
