package services

import (
	"testing"
	"time"

	"go.laravel.com/config"
)

func TestOTPConfigTTL(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantTTL time.Duration
		wantErr bool
	}{
		{
			name:    "default TTL when OTP_TTL is unset",
			env:     map[string]string{},
			wantTTL: 120 * time.Second,
		},
		{
			name: "custom TTL",
			env: map[string]string{
				"OTP_TTL": "180s",
			},
			wantTTL: 180 * time.Second,
		},
		{
			name: "invalid TTL",
			env: map[string]string{
				"OTP_TTL": "abc",
			},
			wantTTL: 120 * time.Second,
			wantErr: true,
		},
		{
			name: "zero TTL",
			env: map[string]string{
				"OTP_TTL": "0s",
			},
			wantTTL: 120 * time.Second,
			wantErr: true,
		},
		{
			name: "negative TTL",
			env: map[string]string{
				"OTP_TTL": "-30s",
			},
			wantTTL: 120 * time.Second,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			envVars := map[string]string{
				"JWT_SECRET": "test-secret",
			}

			for key, value := range tt.env {
				envVars[key] = value
			}

			env := config.NewEnv(envVars)

			services := New(env, nil)

			if services.OTP.TTL != tt.wantTTL {
				t.Errorf(
					"OTP.TTL = %v, want %v",
					services.OTP.TTL,
					tt.wantTTL,
				)
			}

			if tt.wantErr && env.Err() == nil {
				t.Error("expected configuration error, got nil")
			}

			if !tt.wantErr && env.Err() != nil {
				t.Errorf("unexpected configuration error: %v", env.Err())
			}
		})
	}
}
