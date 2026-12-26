package auth

import "testing"

func TestPolicy(t *testing.T) {
	for _, allow := range []bool{true, false} {
		for _, require := range []bool{true, false} {
			p := Policy{AllowSignup: allow, RequireEmailVerification: require}
			if err := p.CheckSignup(); allow && err != nil || !allow && err != ErrSignupDisabled {
				t.Fatalf("%+v signup: %v", p, err)
			}
			if err := p.NeedsVerification(false); require && err != ErrEmailUnverified || !require && err != nil {
				t.Fatalf("%+v unverified: %v", p, err)
			}
			if err := p.NeedsVerification(true); err != nil {
				t.Fatalf("%+v verified: %v", p, err)
			}
		}
	}
}
