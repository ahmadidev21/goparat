package registrations

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/mail"
	"go.laravel.com/queue"

	"app/jobs"
	"app/mails"
)

// DeliverVerificationCode queues the verification code for delivery.
// Email has priority when both email and mobile are provided.
func DeliverVerificationCode(
	ctx context.Context,
	email, mobile *string,
	code string,
	ttl time.Duration,
) error {
	if email != nil {
		return mail.To(mail.Addr(*email)).Queue(
			ctx,
			mails.VerificationCode{
				Code: code,
				TTL:  ttl,
			},
		)
	}

	if mobile == nil {
		return fmt.Errorf("email or mobile is required")
	}

	encryptedCode, err := crypt.EncryptString(ctx, code)
	if err != nil {
		return err
	}

	_, err = queue.Dispatch(ctx, jobs.WriteSMSMock{
		Recipient:     *mobile,
		EncryptedCode: encryptedCode,
	})

	return err
}
