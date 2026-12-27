package services

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateAccessToken(t *testing.T) {
	const secret = "test-secret-for-jwt-unit-test"

	accessTTL := 15 * time.Minute

	service := &Services{
		JWT: JWTConfig{
			Secret:    secret,
			AccessTTL: accessTTL,
		},
	}

	tokenString, err := service.GenerateAccessToken(123)

	if err != nil {
		t.Fatalf("GenerateAccessToken returned error: %v", err)
	}

	if tokenString == "" {
		t.Fatal("expected a JWT token, got empty string")
	}

	//in order to read jwt data(payload data) from parseWithClame and put to this claim 
	claims := &jwt.RegisteredClaims{}

	//Read and validate token
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				t.Fatalf("unexpected signing method: %v", token.Method)
			}

			return []byte(secret), nil
		},
		jwt.WithValidMethods([]string{
			jwt.SigningMethodHS256.Alg(),
		}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)

	if err != nil {
		t.Fatalf("failed to parse generated JWT: %v", err)
	}

	if !token.Valid {
		t.Fatal("generated JWT is not valid")
	}

	if claims.Subject != "123" {
		t.Errorf("expected subject 123, got %s", claims.Subject)
	}

	if claims.IssuedAt == nil {
		t.Fatal("expected issued-at claim")
	}

	if claims.ExpiresAt == nil {
		t.Fatal("expected expiration claim")
	}

	actualTTL := claims.ExpiresAt.Time.Sub(claims.IssuedAt.Time)

	if actualTTL != accessTTL {
		t.Errorf("expected TTL %v, got %v", accessTTL, actualTTL)
	}
}

func TestGenerateAccessTokenRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name   string
		userID int64
		config JWTConfig
	}{
		{
			name:   "invalid user ID",
			userID: 0,
			config: JWTConfig{
				Secret:    "test-secret",
				AccessTTL: 15 * time.Minute,
			},
		},
		{
			name:   "missing secret",
			userID: 123,
			config: JWTConfig{
				AccessTTL: 15 * time.Minute,
			},
		},
		{
			name:   "invalid TTL",
			userID: 123,
			config: JWTConfig{
				Secret:    "test-secret",
				AccessTTL: 0,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &Services{
				JWT: tt.config,
			}

			token, err := service.GenerateAccessToken(tt.userID)

			if err == nil {
				t.Fatal("expected an error, got nil")
			}

			if token != "" {
				t.Errorf("expected empty token, got %s", token)
			}
		})
	}
}
