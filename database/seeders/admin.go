package seeders

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// ErrAdminEmailTaken means SEED_ADMIN_EMAIL belongs to an account that isn't
// a platform admin. The seeder never promotes an existing account: anyone
// who can create accounts (such as a shop owner adding staff) could have
// made it. Promote it on purpose with `admin:create --promote`.
var ErrAdminEmailTaken = errors.New("seed admin: SEED_ADMIN_EMAIL belongs to an account that isn't a platform admin; the seeder won't promote it (run `admin:create --promote <email>` if that's intended)")

// WeakPassword reports why a password can't be used for an account that the
// seeder or admin:create makes in production, or "" when it's fine.
func WeakPassword(password string) string {
	switch {
	case password == "":
		return "is empty"
	case len(password) < 8:
		return "is shorter than 8 characters"
	case strings.EqualFold(password, "password"):
		return `is "password"`
	}

	return ""
}

// admin makes sure the platform admin from SEED_ADMIN_EMAIL and
// SEED_ADMIN_PASSWORD exists. Without both it does nothing. It only ever
// creates the account: when one with that email exists it must already be
// an admin (and keeps its password), or the seeder fails.
func admin(ctx context.Context) error {
	email := strings.ToLower(strings.TrimSpace(os.Getenv("SEED_ADMIN_EMAIL")))
	password := os.Getenv("SEED_ADMIN_PASSWORD")
	if email == "" || password == "" {
		return nil
	}
	if problem := WeakPassword(password); problem != "" && (config.From(ctx).App.Env == config.Production || len(password) < 8) {
		return fmt.Errorf("seed admin: SEED_ADMIN_PASSWORD %s", problem)
	}

	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if err == nil {
		if user.SuperAdmin {
			return nil
		}

		return ErrAdminEmailTaken
	}
	if !db.IsNotFound(err) {
		return err
	}

	_, err = CreateAdmin(ctx, "Chhapo Admin", email, password)

	return err
}

// CreateAdmin creates a platform admin who works at no shop.
func CreateAdmin(ctx context.Context, name, email, password string) (models.User, error) {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return models.User{}, err
	}

	user := models.User{Name: name, Email: strings.ToLower(strings.TrimSpace(email)), Password: hashed, SuperAdmin: true}
	if err := model.Create(ctx, &user); err != nil {
		return models.User{}, fmt.Errorf("create admin: %w", err)
	}

	return user, nil
}
