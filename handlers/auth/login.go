package auth

import (
	"net/http"
	"strings"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/registrations"
	"app/models"
	"app/services"
)

func Login(r *web.Request) *web.Response {
	// 1. Validate login request.
	form, err := r.Validate[LoginRequest]()
	if err != nil {
		return web.Fail(err)
	}

	// 2. Normalize login identifier.
	var login string

	if form.Email != nil {
		login = strings.ToLower(strings.TrimSpace(*form.Email))
	} else {
		login = registrations.NormalizeMobile(*form.Mobile)
	}

	// 3. Verify credentials using Laravel Go Auth.
	user, err := laravelauth.Validate[models.User](
		r,
		login,
		form.Password,
	)
	if err != nil {
		return web.Fail(err)
	}

	// 4. Reject invalid credentials.
	if user == nil {
		return web.JSON(map[string]any{
			"message": "اطلاعات ورود صحیح نیست.",
		}).WithStatus(http.StatusUnauthorized)
	}

	// 5. Check account verification.
	if user.VerifiedAt == nil {
		return web.JSON(map[string]any{
			"message": "حساب کاربری هنوز فعال نشده است.",
		}).WithStatus(http.StatusForbidden)
	}

	// 6. Generate JWT access token.
	service := services.From(r)

	token, err := service.GenerateAccessToken(user.ID)
	if err != nil {
		return web.Fail(err)
	}

	// 7. Return authentication response.
	return web.JSON(map[string]any{
		"access_token": token,
		"token_type":   "Bearer",
		"expires_in":   int64(service.JWT.AccessTTL.Seconds()),
		"user": map[string]any{
			"id":     user.ID,
			"name":   user.Name,
			"email":  user.Email,
			"mobile": user.Mobile,
		},
	})
}
