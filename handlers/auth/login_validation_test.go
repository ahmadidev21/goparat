package auth

import (
	"context"
	"testing"

	"go.laravel.com/validation"
)

func TestLoginValidation(t *testing.T) {
	tests := []struct {
		name      string
		form      LoginRequest
		wantValid bool
	}{
		{
			name: "both identifiers are empty",
			form: LoginRequest{
				Password: "password123",
			},
			wantValid: false,
		},
		{
			name: "valid email",
			form: LoginRequest{
				Email:    stringPointer("user@example.com"),
				Password: "password123",
			},
			wantValid: true,
		},
		{
			name: "invalid email",
			form: LoginRequest{
				Email:    stringPointer("invalid-email"),
				Password: "password123",
			},
			wantValid: false,
		},
		{
			name: "valid mobile",
			form: LoginRequest{
				Mobile:   stringPointer("09123456789"),
				Password: "password123",
			},
			wantValid: true,
		},
		{
			name: "invalid mobile",
			form: LoginRequest{
				Mobile:   stringPointer("123456"),
				Password: "password123",
			},
			wantValid: false,
		},
		{
			name: "both identifiers are provided",
			form: LoginRequest{
				Email:    stringPointer("user@example.com"),
				Mobile:   stringPointer("09123456789"),
				Password: "password123",
			},
			wantValid: false,
		},
		{
			name: "empty password",
			form: LoginRequest{
				Email: stringPointer("user@example.com"),
			},
			wantValid: false,
		},
		{
			name: "short password",
			form: LoginRequest{
				Email:    stringPointer("user@example.com"),
				Password: "1234567",
			},
			wantValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs, err := (validation.Validator{}).Validate(
				context.Background(),
				validation.Input{
					Target: &tt.form,
				},
			)

			if err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}

			gotValid := len(errs) == 0

			if gotValid != tt.wantValid {
				t.Errorf(
					"expected valid=%v, got valid=%v, errors=%v",
					tt.wantValid,
					gotValid,
					errs,
				)
			}
		})
	}
}

func stringPointer(value string) *string {
	return &value
}
