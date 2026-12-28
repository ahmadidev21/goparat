package registrations

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	// Validate registration data.
	form, err := r.Validate[Register]()
	if err != nil {
		return web.Fail(err)
	}

	// Normalize optional email.
	if form.Email != nil {
		email := strings.TrimSpace(*form.Email)

		if email == "" {
			form.Email = nil
		} else {
			form.Email = &email
		}
	}

	// Normalize optional mobile number.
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

	// Check email uniqueness.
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

	// Check mobile uniqueness.
	if form.Mobile != nil {
		exists, err := model.Query[models.User]().
			WhereEq("mobile", *form.Mobile).
			Exists(r)

		if err != nil {
			return web.Fail(err)
		}

		if exists {
			return web.JSON(map[string]any{
				"message": "این شماره موبایل قبلاً ثبت‌نام کرده است.",
			}).WithStatus(http.StatusConflict)
		}
	}

	// Hash password.
	hashedPassword, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	// Prepare user.
	user := models.User{
		Name:     form.Name,
		Email:    form.Email,
		Mobile:   form.Mobile,
		Password: hashedPassword,
	}

	otpTTL := services.From(r).OTP.TTL

	// Create user, save verification code and queue delivery.
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &user); err != nil {
			return err
		}

		// Generate verification code.
		code, err := GenerateVerificationCode()
		if err != nil {
			return err
		}

		// Hash verification code.
		hashedCode, err := hash.Make(ctx, code)
		if err != nil {
			return err
		}

		// Set expiration time.
		expiresAt := time.Now().UTC().Add(otpTTL)

		// Save verification code and expiration.
		if err := model.Update(ctx, &user, db.Values{
			"verify_code":             hashedCode,
			"verification_expires_at": expiresAt,
		}); err != nil {
			return err
		}

		// Queue verification code delivery.
		return DeliverVerificationCode(
			ctx,
			form.Email,
			form.Mobile,
			code,
			otpTTL,
		)
	})

	if err != nil {
		return web.Fail(err)
	}

	// Return registration response.
	message := "ثبت‌نام انجام شد. کد فعال‌سازی در صف ارسال ایمیل قرار گرفت."

	if form.Email == nil {
		message = "ثبت‌نام انجام شد. کد فعال‌سازی در صف پردازش پیامک شبیه‌سازی‌شده قرار گرفت."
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
