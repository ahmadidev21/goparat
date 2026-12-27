package registrations

import (
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// VerifyRegistrationRequest represents the verification request.
type VerifyRegistrationRequest struct {
	Email  *string `json:"email" transform:"lowercase"`
	Mobile *string `json:"mobile"`
	Code   string  `json:"code"`
}

// Rules validates the registration verification request.
func (f *VerifyRegistrationRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email,
			rule.Bail,
			rule.Email,
			rule.Max(100),
		),
		rule.Field(&f.Mobile,
			rule.Bail,
			rule.Regex(`^(0098|\+?98|0)9\d{9}$`),
		),
		rule.Field(&f.Code,
			rule.Required,
			rule.Regex(`^\d{6}$`),
		),
	)
}

// VerifyRegistration verifies a user's registration using email or mobile.
func VerifyRegistration(r *web.Request) *web.Response {

	// 1. Validate request
	form, err := r.Validate[VerifyRegistrationRequest]()
	if err != nil {
		return web.Fail(err)
	}

	// 2. Determine registration identifier
	email := ""

	if form.Email != nil {
		email = strings.TrimSpace(*form.Email)
	}

	mobile := ""

	if form.Mobile != nil {
		mobile = strings.TrimSpace(*form.Mobile)
	}

	// At least one identifier is required.
	if email == "" && mobile == "" {
		return web.Invalid(
			"email",
			"وارد کردن ایمیل یا شماره موبایل الزامی است.",
		)
	}

	// 3. Find user by email or mobile
	var user models.User

	if email != "" {

		// Email has priority when both identifiers are provided.
		user, err = model.Query[models.User]().
			WhereEq("email", email).
			First(r)

	} else {

		// Normalize mobile before searching.
		mobile = NormalizeMobile(mobile)

		user, err = model.Query[models.User]().
			WhereEq("mobile", mobile).
			First(r)
	}

	if err != nil {
		if db.IsNotFound(err) {
			return web.Invalid(
				"code",
				"کد فعال‌سازی معتبر نیست یا منقضی شده است.",
			)
		}

		return web.Fail(err)
	}

	// 4. Check whether the account is already verified
	if user.VerifiedAt != nil {
		return web.JSON(map[string]any{
			"message": "حساب کاربری قبلاً فعال شده است.",
		}).WithStatus(http.StatusConflict)
	}

	// 5. Check whether verification code exists
	if user.VerifyCode == nil || user.VerificationExpiresAt == nil {
		return web.Invalid(
			"code",
			"کد فعال‌سازی معتبر نیست یا منقضی شده است.",
		)
	}

	// 6. Check expiration
	if time.Now().UTC().After(*user.VerificationExpiresAt) {
		return web.Invalid(
			"code",
			"کد فعال‌سازی معتبر نیست یا منقضی شده است.",
		)
	}

	// 7. Compare submitted code with stored hash
	if !hash.Check(form.Code, *user.VerifyCode) {
		return web.Invalid(
			"code",
			"کد فعال‌سازی معتبر نیست یا منقضی شده است.",
		)
	}

	// 8. Activate account and remove verification code
	now := time.Now().UTC()

	err = model.Update(r, &user, db.Values{
		"verified_at":             now,
		"verify_code":             nil,
		"verification_expires_at": nil,
	})

	if err != nil {
		return web.Fail(err)
	}

	// 9. Return success response
	return web.JSON(map[string]any{
		"message": "حساب کاربری با موفقیت فعال شد.",
		"user": map[string]any{
			"id":         user.ID,
			"name":       user.Name,
			"email":      user.Email,
			"mobile":     user.Mobile,
			"verified_at": now,
		},
	})
}