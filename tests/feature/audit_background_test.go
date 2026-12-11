package feature

import (
	"context"
	"testing"

	"app/models"
)

// Jobs, commands and scheduled tasks have no authentication in their
// context; the activity log must skip them instead of panicking.
func TestSignedInUserIsNilWithoutAuthentication(t *testing.T) {
	if user := models.SignedInUser(context.Background()); user != nil {
		t.Fatalf("expected no user, got %v", user)
	}
}
