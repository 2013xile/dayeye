package totp

import (
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestTOTP(t *testing.T) {
	// Low six digits of RFC 6238 Appendix B SHA-1 values.
	secret := encoding.EncodeToString([]byte("12345678901234567890"))
	for unix, code := range map[int64]string{59: "287082", 1111111109: "081804", 1111111111: "050471", 1234567890: "005924", 2000000000: "279037", 20000000000: "353130"} {
		for d := -2; d <= 2; d++ {
			now := time.Unix(unix+30*int64(d), 0)
			step, ok := Verify(secret, code, now, -1)
			if ok != (d >= -1 && d <= 1) || ok && step != unix/30 {
				t.Fatal(unix, d, step)
			}
			if _, ok := Verify(secret, code, now, unix/30); ok {
				t.Fatal("replayed")
			}
		}
	}
	for _, v := range []string{"", "!!!", "0"} {
		if _, ok := Verify(v, "123456", time.Now(), 0); ok {
			t.Fatal(v)
		}
	}
	s, err := GenerateSecret()
	if err != nil || !regexp.MustCompile("^[A-Z2-7]{32}$").MatchString(s) {
		t.Fatal(err)
	}
	u, err := url.Parse(URI("My Org", "a+b@example.com", s))
	if err != nil || u.Host != "totp" || u.Scheme != "otpauth" || u.Path != "/My Org:a+b@example.com" || u.Query().Get("secret") != s || u.Query().Get("issuer") != "My Org" {
		t.Fatal(u, err)
	}
	svg, err := QRSvg("<script>alert()</script>")
	if err != nil || !strings.HasPrefix(svg, "<svg ") || strings.Contains(svg, "script") {
		t.Fatal(err)
	}
	if _, err = QRSvg(strings.Repeat("a", 5000)); err == nil {
		t.Fatal("oversized QR")
	}
}
