package jobs

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/storage"
)

type WriteSMSMock struct {
	Recipient     string
	EncryptedCode string
}

func (j WriteSMSMock) Handle(ctx context.Context) error {
	// Decrypt OTP
	code, err := crypt.DecryptString(ctx, j.EncryptedCode)
	if err != nil {
		return err
	}

	// Build simulated SMS content
	content := fmt.Sprintf(
		"================================\n"+
			"SIMULATED SMS\n"+
			"================================\n"+
			"To: %s\n"+
			"Message: Your verification code is %s\n"+
			"Created At: %s\n"+
			"================================\n",
		j.Recipient,
		code,
		time.Now().UTC().Format(time.RFC3339),
	)

	// Create a unique file for each SMS
	filename := fmt.Sprintf(
		"sms-mock/%s.txt",
		time.Now().UTC().Format("20060102T150405.000000000"),
	)

	return storage.Put(ctx, filename, []byte(content))
}