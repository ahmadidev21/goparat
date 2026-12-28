package auth

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Authenticate(r *web.Request) (*models.User, error) {
	// 1. دریافت JWT از Authorization Header
	token := r.BearerToken()

	if token == "" {
		return nil, nil
	}

	// 2. اعتبارسنجی JWT و استخراج User ID
	userID, err := services.From(r).ParseAccessToken(token)
	if err != nil {
		return nil, nil
	}

	// 3. پیدا کردن کاربر در دیتابیس
	user, err := model.Query[models.User]().
		WhereEq("id", userID).
		First(r)

	// 4. اگر کاربر وجود نداشت، احراز هویت رد شود
	if db.IsNotFound(err) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &user, nil
}

