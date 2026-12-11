package totp

import (
	"strings"
	"testing"
	"time"
)

// The SHA-1 test vectors from RFC 6238, appendix B: the ASCII key
// "12345678901234567890" and 8-digit codes.
func TestRFC6238Vectors(t *testing.T) {
	key := []byte("12345678901234567890")

	vectors := []struct {
		unix int64
		code string
	}{
		{59, "94287082"},
		{1111111109, "07081804"},
		{1111111111, "14050471"},
		{1234567890, "89005924"},
		{2000000000, "69279037"},
		{20000000000, "65353130"},
	}
	for _, v := range vectors {
		if got := Code(key, Step(time.Unix(v.unix, 0)), 8); got != v.code {
			t.Errorf("T=%d: code = %s, want %s", v.unix, got, v.code)
		}
	}
}

func TestSixDigitCodesAreTheLastDigitsOfTheRFCVectors(t *testing.T) {
	secret := encoding.EncodeToString([]byte("12345678901234567890"))

	code, err := At(secret, time.Unix(59, 0))
	if err != nil || code != "287082" {
		t.Fatalf("At = %q, %v; want 287082", code, err)
	}
}

func TestVerifyAllowsOneStepOfClockSkew(t *testing.T) {
	secret := NewSecret()
	now := time.Unix(1_700_000_000, 0)

	for _, offset := range []time.Duration{-Period, 0, Period} {
		code, _ := At(secret, now.Add(offset))
		step, ok := Verify(secret, code, now)
		if !ok || step != Step(now.Add(offset)) {
			t.Errorf("offset %v: Verify = %d, %v", offset, step, ok)
		}
	}

	old, _ := At(secret, now.Add(-3*Period))
	if _, ok := Verify(secret, old, now); ok {
		t.Error("a code from 90 seconds ago should be refused")
	}
}

func TestVerifyRefusesMalformedCodes(t *testing.T) {
	secret := NewSecret()
	for _, code := range []string{"", "12345", "1234567", "abcdef"} {
		if _, ok := Verify(secret, code, time.Now()); ok {
			t.Errorf("Verify(%q) should fail", code)
		}
	}
	if _, ok := Verify("not base32!", "123456", time.Now()); ok {
		t.Error("a broken secret should never verify")
	}
}

func TestVerifyIgnoresSpacesInTheCode(t *testing.T) {
	secret := NewSecret()
	now := time.Now()
	code, _ := At(secret, now)

	if _, ok := Verify(secret, code[:3]+" "+code[3:], now); !ok {
		t.Fatal("a code typed as 123 456 should verify")
	}
}

func TestNewSecretsAre160BitsOfBase32(t *testing.T) {
	a, b := NewSecret(), NewSecret()
	if a == b {
		t.Fatal("two secrets should differ")
	}
	key, err := Decode(strings.ToLower(a))
	if err != nil || len(key) != SecretBytes {
		t.Fatalf("Decode = %d bytes, %v", len(key), err)
	}
}

func TestURIForAuthenticatorApps(t *testing.T) {
	uri := URI("JBSWY3DPEHPK3PXP", "Chhapo", "owner@example.com")

	for _, part := range []string{"otpauth://totp/Chhapo:owner@example.com?", "secret=JBSWY3DPEHPK3PXP", "issuer=Chhapo", "digits=6", "period=30"} {
		if !strings.Contains(uri, part) {
			t.Errorf("URI %q lacks %q", uri, part)
		}
	}
}
