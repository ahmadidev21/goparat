package auth

import (
	"go.laravel.com/web"

	"app/models"
)

func Me(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	return web.JSON(map[string]any{
		"id":     user.ID,
		"name":   user.Name,
		"email":  user.Email,
		"mobile": user.Mobile,
	})
}
