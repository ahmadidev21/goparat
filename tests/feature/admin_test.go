package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func TestAdminRoutesRequireAuthenticationAndAdminRole(t *testing.T) {
	// Build application with a test JWT secret.
	client := tests.New(t, laraveltest.Env(map[string]string{
		"JWT_SECRET": "test-secret-for-admin-middleware",
	}))

	// Create a normal user.
	normalUser := client.Create(factories.User, func(user *models.User) {
		user.Type = "user"
	})

	// Create an admin user.
	adminUser := client.Create(factories.User, func(user *models.User) {
		user.Type = "admin"
	})

	// Generate JWT for normal user.
	normalToken, err := services.From(client.Context()).
		GenerateAccessToken(normalUser.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Generate JWT for admin user.
	adminToken, err := services.From(client.Context()).
		GenerateAccessToken(adminUser.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Case 1: Request without token.
	client.GetJSON("/api/admin/me").
		AssertUnauthorized()

	// Case 2: Authenticated normal user.
	client.WithToken(normalToken).
		GetJSON("/api/admin/me").
		AssertStatus(http.StatusForbidden)

	// Case 3: Authenticated admin user.
	client.WithToken(adminToken).
		GetJSON("/api/admin/me").
		AssertOK()
}
