
package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestRegistrationVerificationCodeTTL(t *testing.T) {
	testsCases := []struct {
		name       string
		otpTTL     string
		wantTTL    time.Duration
	}{
		{
			name:    "default OTP TTL is 120 seconds",
			otpTTL:  "",
			wantTTL: 120 * time.Second,
		},
		{
			name:    "custom OTP TTL is respected",
			otpTTL:  "180s",
			wantTTL: 180 * time.Second,
		},
	}

	for _, tc := range testsCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t, laraveltest.Env(map[string]string{
				"JWT_SECRET": "test-secret-for-registration",
				"OTP_TTL":    tc.otpTTL,
			}))

			email := "otp-test@example.test"
			startedAt := time.Now().UTC()

			response := client.PostJSON("/api/register", map[string]any{
				"email":                 email,
				"password":              "password123",
				"password_confirmation": "password123",
			})

			response.AssertSuccessful()

			user, err := model.Query[models.User]().
				WhereEq("email", email).
				First(client.Context())

			if err != nil {
				t.Fatalf("failed to retrieve registered user: %v", err)
			}

			if user.VerificationExpiresAt == nil {
				t.Fatal("verification_expires_at must not be nil")
			}

			minExpected := startedAt.Add(tc.wantTTL)
			maxExpected := time.Now().UTC().Add(tc.wantTTL)

			if user.VerificationExpiresAt.Before(minExpected) ||
				user.VerificationExpiresAt.After(maxExpected) {
				t.Fatalf(
					"unexpected OTP expiration: got %v, expected between %v and %v",
					*user.VerificationExpiresAt,
					minExpected,
					maxExpected,
				)
			}
		})
	}
}
