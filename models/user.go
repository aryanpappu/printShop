package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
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
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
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
