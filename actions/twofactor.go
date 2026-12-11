package actions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/totp"
)

// RecoveryCodeCount is how many one-time recovery codes a user gets.
const RecoveryCodeCount = 10

// recoveryAlphabet leaves out look-alike characters, so a code copied from
// paper is easy to type.
const recoveryAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

// ErrTwoFactorCode means a code didn't match, or was already used.
var ErrTwoFactorCode = errors.New("two-factor: the code is wrong or was already used")

// TwoFactorEnabled reports whether the user has confirmed two-factor login.
func TwoFactorEnabled(user *models.User) bool {
	return user != nil && user.TwoFactorConfirmedAt != nil && user.TwoFactorSecret != nil && user.TwoFactorSecret.Value != ""
}

// StartTwoFactor gives the user a new secret to add to their authenticator
// app. Two-factor login isn't on until they confirm a code from it. The
// secret is encrypted with the app key before it's stored.
func StartTwoFactor(ctx context.Context, user *models.User) (string, error) {
	secret := totp.NewSecret()

	err := model.Update(ctx, user, db.Values{
		"two_factor_secret":         secret,
		"two_factor_confirmed_at":   nil,
		"two_factor_recovery_codes": nil,
		"two_factor_last_step":      nil,
	})
	if err != nil {
		return "", fmt.Errorf("two-factor: start: %w", err)
	}

	return secret, nil
}

// ConfirmTwoFactor turns two-factor login on once the user types a code
// from their app, and returns their new recovery codes, which are shown
// once and stored only as hashes. Remember-me cookies issued before stop
// working, so every device has to pass the new check.
func ConfirmTwoFactor(ctx context.Context, user *models.User, code string) ([]string, error) {
	if user.TwoFactorSecret == nil || user.TwoFactorSecret.Value == "" || user.TwoFactorConfirmedAt != nil {
		return nil, ErrTwoFactorCode
	}

	step, ok := totp.Verify(user.TwoFactorSecret.Value, code, date.Now(ctx))
	if !ok {
		return nil, ErrTwoFactorCode
	}

	codes, hashes := newRecoveryCodes()
	err := model.Update(ctx, user, db.Values{
		"two_factor_confirmed_at":   date.Now(ctx),
		"two_factor_recovery_codes": db.NewJSON(hashes),
		"two_factor_last_step":      step,
		"remember_token":            rand.Text(),
	})
	if err != nil {
		return nil, fmt.Errorf("two-factor: confirm: %w", err)
	}

	return codes, nil
}

// DisableTwoFactor turns two-factor login off and forgets the secret.
func DisableTwoFactor(ctx context.Context, user *models.User) error {
	return model.Update(ctx, user, db.Values{
		"two_factor_secret":         nil,
		"two_factor_confirmed_at":   nil,
		"two_factor_recovery_codes": nil,
		"two_factor_last_step":      nil,
	})
}

// RegenerateRecoveryCodes replaces the user's recovery codes.
func RegenerateRecoveryCodes(ctx context.Context, user *models.User) ([]string, error) {
	codes, hashes := newRecoveryCodes()
	if err := model.Update(ctx, user, db.Values{"two_factor_recovery_codes": db.NewJSON(hashes)}); err != nil {
		return nil, fmt.Errorf("two-factor: recovery codes: %w", err)
	}

	return codes, nil
}

// RecoveryCodesLeft counts the user's unused recovery codes.
func RecoveryCodesLeft(user *models.User) int {
	if user.TwoFactorRecoveryCodes == nil {
		return 0
	}

	return len(user.TwoFactorRecoveryCodes.V)
}

// VerifyTwoFactorCode checks a code from the user's app at sign-in. A code
// is accepted once: the time step it matched is stored, and a code from
// that step or an earlier one is refused, so a code seen over someone's
// shoulder can't be used again.
func VerifyTwoFactorCode(ctx context.Context, user *models.User, code string) error {
	if !TwoFactorEnabled(user) {
		return ErrTwoFactorCode
	}

	step, ok := totp.Verify(user.TwoFactorSecret.Value, code, date.Now(ctx))
	if !ok {
		return ErrTwoFactorCode
	}

	claimed, err := db.Table("users").
		WhereEq("id", user.ID).
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereNull("two_factor_last_step").OrWhereLt("two_factor_last_step", step)
		}).
		Update(ctx, db.Values{"two_factor_last_step": step})
	if err != nil {
		return fmt.Errorf("two-factor: verify: %w", err)
	}
	if claimed == 0 {
		return ErrTwoFactorCode
	}

	return nil
}

// UseRecoveryCode signs in with one of the user's recovery codes, which
// then stops working. It returns how many codes are left.
func UseRecoveryCode(ctx context.Context, userID int64, code string) (int, error) {
	hash := hashRecoveryCode(code)
	left := 0

	err := db.Transaction(ctx, func(ctx context.Context) error {
		user, err := model.Query[models.User]().WhereEq("id", userID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if !TwoFactorEnabled(&user) || user.TwoFactorRecoveryCodes == nil {
			return ErrTwoFactorCode
		}

		hashes := user.TwoFactorRecoveryCodes.V
		found := -1
		for i, stored := range hashes {
			if subtle.ConstantTimeCompare([]byte(stored), []byte(hash)) == 1 {
				found = i
			}
		}
		if found < 0 {
			return ErrTwoFactorCode
		}

		rest := slices.Delete(slices.Clone(hashes), found, found+1)
		left = len(rest)

		return model.Update(ctx, &user, db.Values{"two_factor_recovery_codes": db.NewJSON(rest)})
	})

	return left, err
}

func newRecoveryCodes() (codes, hashes []string) {
	for range RecoveryCodeCount {
		buf := make([]byte, 10)
		_, _ = rand.Read(buf)

		var b strings.Builder
		for i, c := range buf {
			if i == 5 {
				b.WriteByte('-')
			}
			b.WriteByte(recoveryAlphabet[int(c)%len(recoveryAlphabet)])
		}

		codes = append(codes, b.String())
		hashes = append(hashes, hashRecoveryCode(b.String()))
	}

	return codes, hashes
}

// hashRecoveryCode hashes a recovery code as typed, ignoring case, spaces
// and dashes. The codes are random, so a fast hash is enough.
func hashRecoveryCode(code string) string {
	clean := strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(strings.TrimSpace(code)))
	sum := sha256.Sum256([]byte("chhapo-recovery:" + clean))

	return hex.EncodeToString(sum[:])
}

// TwoFactorURI is the address the setup QR code holds.
func TwoFactorURI(issuer string, user *models.User) string {
	if user.TwoFactorSecret == nil {
		return ""
	}

	return totp.URI(user.TwoFactorSecret.Value, issuer, user.Email)
}
