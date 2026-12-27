package registrations

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/jobs"
	"app/mails"
	"app/models"
)

type Register struct {
	Name                 *string `json:"name"`
	Email                *string `json:"email" transform:"lowercase"`
	Mobile               *string `json:"mobile"`
	Password             string  `json:"password"`
	PasswordConfirmation string  `json:"password_confirmation"`
}

func (f *Register) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Max(100),
		),

		// Email validation
		rule.Field(&f.Email,
			rule.Bail,
			rule.Email,
			rule.Max(100),
			// model.Unique[models.User]("email"),
		),

		// Mobile validation BEFORE normalization
		rule.Field(&f.Mobile,
			rule.Bail,
			rule.Regex(`^(0098|\+?98|0)9\d{9}$`),
		),

		rule.Field(&f.Password,
			rule.Required,
			rule.Min(8),
			hash.Password,
			rule.Confirmed,
		),
	)
}

// var mobilePattern = regexp.MustCompile(
// 	`^(0098|\+?98|0)9\d{9}$`,
// )

func NormalizeMobile(value string) string {
	value = strings.TrimSpace(value)

	if len(value) < 10 {
		return value
	}

	return "+98" + value[len(value)-10:]
}

func GenerateVerificationCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%06d", n.Int64()), nil
}

func Store(r *web.Request) *web.Response {
	// 1. Validate request
	form, err := r.Validate[Register]()
	if err != nil {
		return web.Fail(err)
	}

	// 2. Clean optional email
	if form.Email != nil {
		email := strings.TrimSpace(*form.Email)

		if email == "" {
			form.Email = nil
		} else {
			form.Email = &email
		}
	}

	// 3. Normalize mobile AFTER validation
	if form.Mobile != nil {
		mobile := strings.TrimSpace(*form.Mobile)

		if mobile == "" {
			form.Mobile = nil
		} else {
			normalized := NormalizeMobile(mobile)
			form.Mobile = &normalized
		}
	}

	if form.Mobile != nil {
		fmt.Printf("Mobile after normalization: %q\n", *form.Mobile)
		fmt.Printf("Mobile length: %d\n", len(*form.Mobile))
	}

	// 4. At least one identifier is required
	if form.Email == nil && form.Mobile == nil {
		return web.Invalid(
			"email",
			"ایمیل یا شماره موبایل الزامی است.",
		)
	}

	// 5. Check email uniqueness
	if form.Email != nil {
		exists, err := model.Query[models.User]().
			WhereEq("email", *form.Email).
			Exists(r)

		if err != nil {
			return web.Fail(err)
		}

		if exists {
			return web.JSON(map[string]any{
				"message": "این ایمیل قبلاً ثبت‌نام کرده است.",
			}).WithStatus(http.StatusConflict)
		}

	}

	// 6. Check normalized mobile uniqueness
	if form.Mobile != nil {
		exists, err := model.Query[models.User]().
			WhereEq("mobile", *form.Mobile).
			Exists(r)

		if err != nil {
			return web.Fail(err)
		}

		if exists {
			return web.Abortf(
				http.StatusConflict,
				"این شماره موبایل قبلاً ثبت‌ نام کرده است.",
			)
		}

	}

	// 7. Hash password
	hashedPassword, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	// 8. Create user
	user := models.User{
		Name:     form.Name,
		Email:    form.Email,
		Mobile:   form.Mobile,
		Password: hashedPassword,
	}

	// 9. Temporary variable for local development
	var verificationCode string

	// 10. Create user, save OTP and queue email in transaction
	err = db.Transaction(r, func(ctx context.Context) error {

		// Create user
		if err := model.Create(ctx, &user); err != nil {
			return err
		}

		// Generate verification code
		code, err := GenerateVerificationCode()
		if err != nil {
			return err
		}

		// Keep the generated code for the email Mailable
		verificationCode = code

		// Hash verification code
		hashedCode, err := hash.Make(ctx, verificationCode)
		if err != nil {
			return err
		}

		// Set expiration time
		expiresAt := time.Now().UTC().Add(10 * time.Minute)

		// Save verification code and expiration
		if err := model.Update(ctx, &user, db.Values{
			"verify_code":             hashedCode,
			"verification_expires_at": expiresAt,
		}); err != nil {
			return err
		}

		// If email exists, queue the verification email.
		// Email has priority when both email and mobile are provided.
		if form.Email != nil {
			return mail.To(mail.Addr(*form.Email)).Queue(
				ctx,
				mails.VerificationCode{
					Code: verificationCode,
				},
			)
		}

		// Mobile-only registration: dispatch simulated SMS.

		// Encrypt OTP because the Job needs the original code.
		encryptedCode, err := crypt.EncryptString(ctx, verificationCode)
		if err != nil {
			return err
		}

		// Queue the SMS Mock Job.
		_, err = queue.Dispatch(ctx, jobs.WriteSMSMock{
			Recipient:     *form.Mobile,
			EncryptedCode: encryptedCode,
		})


		return err
	})

	if err != nil {
		return web.Fail(err)
	}

	// 11.#TroubleShooting
	// Temporary development output for mobile-only registration. 
	// Remove this after implementing the SMS Mock Job.
	// if form.Email == nil {
	// 	log.Printf(
	// 		"[DEV ONLY] Verification code for user %d: %s",
	// 		user.ID,
	// 		verificationCode,
	// 	)
	// }

	// 12. Response
	message := "ثبت‌نام انجام شد. کد فعال‌سازی در صف ارسال ایمیل قرار گرفت."

	if form.Email == nil {
		message = "ثبت‌نام انجام شد. کد فعال‌سازی در صف پردازش پیامک شبیه‌سازی‌شده قرار گرفت"
	}

	return web.JSON(map[string]any{
		"message": message,
		"user": map[string]any{
			"id":     user.ID,
			"name":   user.Name,
			"email":  user.Email,
			"mobile": user.Mobile,
		},
	})

}
