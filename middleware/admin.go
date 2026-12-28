package middleware

import (
	"net/http"

	"app/models"

	"go.laravel.com/web"
)

type Admin struct{}

func (m Admin) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)

	if user.Type != "admin" {
		return web.JSON(map[string]string{
			"message": "You are not authorized to access this resource.",
		}).WithStatus(http.StatusForbidden)
	}

	return next(r)
}
