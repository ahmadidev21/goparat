package registrations

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func ResendVerificationCode(r *web.Request) *web.Response {
	// Validate request.
	form, err := r.Validate[ResendVerificationCodeRequest]()
	if err != nil {
		return web.Fail(err)
	}

	// Normalize email.
	if form.Email != nil {
		email := strings.TrimSpace(*form.Email)

		if email == "" {
			form.Email = nil
		} else {
			form.Email = &email
		}
	}

	// Normalize mobile.
	if form.Mobile != nil {
		mobile := strings.TrimSpace(*form.Mobile)

		if mobile == "" {
			form.Mobile = nil
		} else {
			normalized := NormalizeMobile(mobile)
			form.Mobile = &normalized
		}
	}

	// At least one identifier is required.
	if form.Email == nil && form.Mobile == nil {
		return web.Invalid(
			"email",
			"ایمیل یا شماره موبایل الزامی است.",
		)
	}

	otpTTL := services.From(r).OTP.TTL

	// Find the user, replace the OTP and queue delivery atomically.
	err = db.Transaction(r, func(ctx context.Context) error {
		query := model.Query[models.User]()

		// Email has priority when both identifiers are provided.
		if form.Email != nil {
			query = query.WhereEq("email", *form.Email)
		} else {
			query = query.WhereEq("mobile", *form.Mobile)
		}

		// Lock the user row to prevent concurrent resend requests.
		user, err := query.LockForUpdate().First(ctx)
		if err != nil {
			if db.IsNotFound(err) {
				return nil
			}

			return err
		}

		// Do not resend codes for verified accounts.
		if user.VerifiedAt != nil {
			return nil
		}

		// Reject requests while the previous code is still valid.
		now := time.Now().UTC()

		if user.VerificationExpiresAt != nil &&
			now.Before(*user.VerificationExpiresAt) {
			return nil
		}

		// Generate a new verification code.
		code, err := GenerateVerificationCode()
		if err != nil {
			return err
		}

		// Hash the new verification code.
		hashedCode, err := hash.Make(ctx, code)
		if err != nil {
			return err
		}

		// Set the new expiration time.
		expiresAt := now.Add(otpTTL)

		// Replace the previous verification code.
		if err := model.Update(ctx, &user, db.Values{
			"verify_code":             hashedCode,
			"verification_expires_at": expiresAt,
		}); err != nil {
			return err
		}

		// Queue delivery using the user's registered identifiers.
		return DeliverVerificationCode(
			ctx,
			user.Email,
			user.Mobile,
			code,
			otpTTL,
		)
	})

	if err != nil {
		return web.Fail(err)
	}

	// Use the same response for existing and non-existing accounts.
	return web.JSON(map[string]any{
		"message": "در صورت وجود حساب کاربری و امکان ارسال مجدد، کد فعال‌سازی ارسال خواهد شد.",
	})
}
