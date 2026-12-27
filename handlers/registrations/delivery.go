package registrations

import (
	"context"
	"fmt"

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
	email *string,
	mobile *string,
	code string,
) error {
	// Email delivery
	if email != nil {
		return mail.To(mail.Addr(*email)).Queue(
			ctx,
			mails.VerificationCode{
				Code: code,
			},
		)
	}

	// Mobile-only registration: queue a simulated SMS.
	if mobile == nil {
		return fmt.Errorf("verification delivery requires an email or mobile number")
	}

	// Encrypt OTP before passing it to the Job.
	encryptedCode, err := crypt.EncryptString(ctx, code)
	if err != nil {
		return err
	}

	// Dispatch the SMS Mock Job.
	_, err = queue.Dispatch(ctx, jobs.WriteSMSMock{
		Recipient:     *mobile,
		EncryptedCode: encryptedCode,
	})

	return err
}
