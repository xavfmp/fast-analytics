package auth

import (
	"encoding/base32"
	"testing"
	"time"
)

// RFC 6238 appendix B, SHA-1, secret "12345678901234567890", 8 digits.
func TestTOTPRFC6238Vectors(t *testing.T) {
	secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString([]byte("12345678901234567890"))
	for _, c := range []struct {
		unix int64
		want string
	}{{59, "94287082"}, {1111111109, "07081804"}, {1111111111, "14050471"}, {1234567890, "89005924"}, {2000000000, "69279037"}, {20000000000, "65353130"}} {
		got, err := totpCode(secret, c.unix/30, 8)
		if err != nil || got != c.want {
			t.Fatalf("t=%d: got %q (%v) want %q", c.unix, got, err, c.want)
		}
	}
}

func TestTOTPVerifyWindowAndReplay(t *testing.T) {
	secret := NewTOTPSecret()
	now := time.Unix(1700000000, 0)
	step := now.Unix() / 30
	code := func(s int64) string { c, _ := totpCode(secret, s, 6); return c }
	if got, ok := VerifyTOTP(secret, code(step), now, 0); !ok || got != step {
		t.Fatalf("current step: %d %v", got, ok)
	}
	if _, ok := VerifyTOTP(secret, code(step-1), now, 0); !ok {
		t.Fatal("previous step must be accepted")
	}
	if _, ok := VerifyTOTP(secret, code(step+1), now, 0); !ok {
		t.Fatal("next step must be accepted")
	}
	if _, ok := VerifyTOTP(secret, code(step+3), now, 0); ok {
		t.Fatal("a code three steps away must be refused")
	}
	if _, ok := VerifyTOTP(secret, code(step), now, step); ok {
		t.Fatal("a step already used must be refused")
	}
	if _, ok := VerifyTOTP(secret, "12345", now, 0); ok {
		t.Fatal("wrong length")
	}
	if _, ok := VerifyTOTP(secret, "abcdef", now, 0); ok {
		t.Fatal("non numeric")
	}
}

func TestTOTPURI(t *testing.T) {
	u := TOTPURI("ABCDEF", "a@x.org", "fastanalytics")
	want := "otpauth://totp/fastanalytics:a@x.org?secret=ABCDEF&issuer=fastanalytics&algorithm=SHA1&digits=6&period=30"
	if u != want {
		t.Fatalf("%s", u)
	}
}

func TestRecoveryCodeFormat(t *testing.T) {
	codes := NewRecoveryCodes(10)
	seen := map[string]bool{}
	for _, c := range codes {
		if len(c) != 14 || c[4] != '-' || c[9] != '-' || seen[c] {
			t.Fatalf("bad or duplicate code %q", c)
		}
		seen[c] = true
		if NormalizeRecovery(c) != NormalizeRecovery(" "+c+" ") || len(NormalizeRecovery(c)) != 12 {
			t.Fatalf("normalisation of %q", c)
		}
	}
	if len(codes) != 10 {
		t.Fatal(len(codes))
	}
}
