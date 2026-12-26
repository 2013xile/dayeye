package auth

import "errors"

var (
	ErrSignupDisabled  = errors.New("signup disabled")
	ErrEmailUnverified = errors.New("email verification required")
)

// Policy controls new registrations and access to verification-gated actions.
type Policy struct {
	AllowSignup              bool `koanf:"allow_signup"`
	RequireEmailVerification bool `koanf:"require_email_verification"`
}

func (p Policy) CheckSignup() error {
	if !p.AllowSignup {
		return ErrSignupDisabled
	}
	return nil
}

func (p Policy) NeedsVerification(verified bool) error {
	if p.RequireEmailVerification && !verified {
		return ErrEmailUnverified
	}
	return nil
}
