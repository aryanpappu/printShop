package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
)

type Role string

const (
	Owner Role = "owner"
	Staff Role = "staff"
)

type User struct {
	ID              int64      `json:"id"`
	ShopID          *int64     `json:"shop_id"`
	Role            Role       `json:"role" db:",default"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	SuperAdmin      bool       `json:"super_admin" db:",default"`
	// Two-factor login (see two_factor.go). The secret is encrypted with
	// the app key, the recovery codes are stored as hashes, and the last
	// time step used stops a code being used twice.
	TwoFactorSecret        *crypt.Encrypted[string] `json:"-"`
	TwoFactorRecoveryCodes *db.JSON[[]string]       `json:"-"`
	TwoFactorConfirmedAt   *time.Time               `json:"two_factor_confirmed_at"`
	TwoFactorLastStep      *int64                   `json:"-"`
	CreatedAt              time.Time                `json:"created_at"`
	UpdatedAt              time.Time                `json:"updated_at"`
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) WorksAt(shopID int64) bool {
	return u.ShopID != nil && *u.ShopID == shopID
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// SignedInUser returns the signed-in user, or nil for a guest and for
// contexts with no authentication at all, such as queued jobs, console
// commands and scheduled tasks (where CurrentUser panics).
func SignedInUser(ctx context.Context) *User {
	if auth.ID(ctx) == "" {
		return nil
	}

	return CurrentUser(ctx)
}
