package registrations

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// GenerateVerificationCode creates a cryptographically secure 6-digit code.
func GenerateVerificationCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%06d", n.Int64()), nil
}
