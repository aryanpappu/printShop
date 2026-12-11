package seeders

import (
	"context"
	"errors"
	"os"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// admin makes sure the platform admin from SEED_ADMIN_EMAIL and
// SEED_ADMIN_PASSWORD exists. Without both it does nothing. An existing
// account keeps its password and is only made an admin.
func admin(ctx context.Context) error {
	email := strings.ToLower(strings.TrimSpace(os.Getenv("SEED_ADMIN_EMAIL")))
	password := os.Getenv("SEED_ADMIN_PASSWORD")
	if email == "" || password == "" {
		return nil
	}
	if len(password) < 8 {
		return errors.New("seed admin: SEED_ADMIN_PASSWORD must be at least 8 characters")
	}

	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if err == nil {
		if user.SuperAdmin {
			return nil
		}

		return model.Update(ctx, &user, db.Values{"super_admin": true})
	}
	if !db.IsNotFound(err) {
		return err
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	user = models.User{Name: "Chhapo Admin", Email: email, Password: hashed, SuperAdmin: true}

	return model.Create(ctx, &user)
}
