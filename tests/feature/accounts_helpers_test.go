package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

// platformAdmin creates a Chhapo admin who works at no shop.
func platformAdmin(client *laraveltest.Client) models.User {
	return client.Create(factories.User, func(u *models.User) { u.SuperAdmin = true })
}

func memberPath(member models.User) string {
	return "/staff/team/" + strconv.FormatInt(member.ID, 10)
}

// reload reads a user again from the database.
func reload(t *testing.T, client *laraveltest.Client, user models.User) models.User {
	t.Helper()

	fresh, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatalf("reload user: %v", err)
	}

	return fresh
}

func assertPassword(t *testing.T, client *laraveltest.Client, user models.User, password string) {
	t.Helper()

	if !hash.Check(password, reload(t, client, user).Password) {
		t.Errorf("user %d's password isn't %q", user.ID, password)
	}
}
