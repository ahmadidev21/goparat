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

func TestParseAccessToken(t *testing.T) {
	const secret = "test-secret-for-jwt-unit-test"

	service := &Services{
		JWT: JWTConfig{
			Secret:    secret,
			AccessTTL: 15 * time.Minute,
		},
	}

	token, err := service.GenerateAccessToken(123)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	userID, err := service.ParseAccessToken(token)
	if err != nil {
		t.Fatalf("failed to parse token: %v", err)
	}

	if userID != 123 {
		t.Errorf("expected user ID 123, got %d", userID)
	}
}

func TestParseAccessTokenRejectsInvalidTokens(t *testing.T) {
	const secret = "test-secret-for-jwt-unit-test"

	now := time.Now().UTC()

	tests := []struct {
		name          string
		token         string
		serviceSecret string
	}{
		{
			name:          "empty token",
			token:         "",
			serviceSecret: secret,
		},
		{
			name:          "malformed token",
			token:         "this-is-not-a-jwt",
			serviceSecret: secret,
		},
		{
			name:          "wrong secret",
			token:         createTestToken(t, secret, "123", now.Add(15*time.Minute)),
			serviceSecret: "another-secret",
		},
		{
			name:          "expired token",
			token:         createTestToken(t, secret, "123", now.Add(-1*time.Minute)),
			serviceSecret: secret,
		},
		{
			name:          "invalid subject",
			token:         createTestToken(t, secret, "invalid-user-id", now.Add(15*time.Minute)),
			serviceSecret: secret,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &Services{
				JWT: JWTConfig{
					Secret: tt.serviceSecret,
				},
			}

			userID, err := service.ParseAccessToken(tt.token)

			if err == nil {
				t.Fatalf(
					"expected an error, got user ID: %d",
					userID,
				)
			}
		})
	}
}

func createTestToken(t *testing.T, secret string, subject string, expiresAt time.Time) string {
	t.Helper()

	claims := jwt.RegisteredClaims{
		Subject:   subject,
		IssuedAt:  jwt.NewNumericDate(time.Now().UTC().Add(-time.Minute)),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	signedToken, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("failed to sign test token: %v", err)
	}

	return signedToken
}
