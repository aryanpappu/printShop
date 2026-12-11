// Package totp implements time-based one-time passwords (RFC 6238) with
// HMAC-SHA1, as authenticator apps such as Google Authenticator, Microsoft
// Authenticator and Aegis expect: 6 digits, a new code every 30 seconds.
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
)

// Defaults used by every authenticator app.
const (
	Digits = 6
	Period = 30 * time.Second
	// Skew is how many 30-second steps before or after now a code is still
	// accepted, for a phone whose clock is a little off.
	Skew = 1
	// SecretBytes is the length of a new secret: 160 bits, as RFC 4226
	// recommends for HMAC-SHA1.
	SecretBytes = 20
)

var encoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// NewSecret returns a random secret, base32 encoded without padding, the
// form people type into an authenticator app.
func NewSecret() string {
	buf := make([]byte, SecretBytes)
	_, _ = rand.Read(buf)

	return encoding.EncodeToString(buf)
}

// Decode reads a base32 secret, ignoring spaces, case and padding.
func Decode(secret string) ([]byte, error) {
	clean := strings.ToUpper(strings.NewReplacer(" ", "", "-", "", "=", "").Replace(secret))

	key, err := encoding.DecodeString(clean)
	if err != nil {
		return nil, fmt.Errorf("totp: decode secret: %w", err)
	}

	return key, nil
}

// Step is the time step (counter) that t falls in.
func Step(t time.Time) int64 {
	return t.Unix() / int64(Period/time.Second)
}

// Code computes the HOTP value (RFC 4226) of key for one counter value, with
// the given number of digits.
func Code(key []byte, counter int64, digits int) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(counter))

	mac := hmac.New(sha1.New, key)
	mac.Write(msg[:])
	sum := mac.Sum(nil)

	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff

	mod := uint32(1)
	for range digits {
		mod *= 10
	}

	return fmt.Sprintf("%0*d", digits, value%mod)
}

// At is the 6-digit code for a base32 secret at time t.
func At(secret string, t time.Time) (string, error) {
	key, err := Decode(secret)
	if err != nil {
		return "", err
	}

	return Code(key, Step(t), Digits), nil
}

// Verify checks a 6-digit code against a base32 secret at time t, allowing
// [Skew] steps either side. It returns the step the code matched, so the
// caller can refuse the same step again (a replayed code). Every candidate
// is compared in constant time.
func Verify(secret, code string, t time.Time) (int64, bool) {
	code = strings.TrimSpace(strings.ReplaceAll(code, " ", ""))
	if len(code) != Digits {
		return 0, false
	}

	key, err := Decode(secret)
	if err != nil {
		return 0, false
	}

	now := Step(t)
	matched, found := int64(0), false
	for step := now - Skew; step <= now+Skew; step++ {
		if subtle.ConstantTimeCompare([]byte(Code(key, step, Digits)), []byte(code)) == 1 && !found {
			matched, found = step, true
		}
	}

	return matched, found
}

// URI is the otpauth:// address an authenticator app reads from a QR code.
// issuer is the app's name and account the user's email.
func URI(secret, issuer, account string) string {
	label := url.PathEscape(issuer) + ":" + url.PathEscape(account)
	query := url.Values{
		"secret":    {secret},
		"issuer":    {issuer},
		"algorithm": {"SHA1"},
		"digits":    {fmt.Sprint(Digits)},
		"period":    {fmt.Sprint(int(Period / time.Second))},
	}

	return "otpauth://totp/" + label + "?" + query.Encode()
}
