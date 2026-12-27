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
