package services

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func (s *Services) GenerateAccessToken(userID int64) (string, error) {
	if userID <= 0 {
		return "", errors.New("invalid user ID")
	}

	if s.JWT.Secret == "" {
		return "", errors.New("JWT secret is not configured")
	}

	if s.JWT.AccessTTL <= 0 {
		return "", errors.New("JWT access TTL must be greater than zero")
	}

	now := time.Now().UTC()

	// put jwt paylod data in order to create token
	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userID, 10),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(s.JWT.AccessTTL)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(s.JWT.Secret))
	if err != nil {
		return "", err
	}

	return signedToken, nil
}

func (s *Services) ParseAccessToken(tokenString string) (int64, error) {
	if tokenString == "" {
		return 0, errors.New("access token is empty")
	}

	if s.JWT.Secret == "" {
		return 0, errors.New("JWT secret is not configured")
	}

	claims := &jwt.RegisteredClaims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("unexpected signing method")
			}

			return []byte(s.JWT.Secret), nil
		},
		jwt.WithValidMethods([]string{
			jwt.SigningMethodHS256.Alg(),
		}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)

	if err != nil {
		return 0, err
	}

	if !token.Valid {
		return 0, errors.New("invalid access token")
	}

	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || userID <= 0 {
		return 0, errors.New("invalid token subject")
	}

	return userID, nil
}
