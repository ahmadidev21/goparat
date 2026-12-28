package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/auth"
	"app/handlers/registrations"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Post("/register", registrations.Store)
	route.Post("/verify-registration", registrations.VerifyRegistration)
	route.Post("/login", auth.Login)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
