package routes

import (
	appmiddleware "app/middleware"

	laravel "go.laravel.com"
	laravelauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	authhandler "app/handlers/auth"
	"app/handlers/registrations"
	"app/models"
)

func API(route *routing.Router, cfg *config.Config) {

	// Public Routes
	route.Get("/version", version)
	route.Post("/register", registrations.Store)
	route.Post("/verify-registration", registrations.VerifyRegistration)
	route.Post("/resend-verification-code", registrations.ResendVerificationCode)
	route.Post("/login", authhandler.Login)

	// Private Routes
	route.Group(func(route *routing.Router) {
		protected := route.Middleware(
			laravelauth.Via[models.User](authhandler.Authenticate),
		)

		protected.Get("/me", authhandler.Me)
	})

	// Admin Routes
	route.Group(func(route *routing.Router) {
		admin := route.Middleware(
			laravelauth.Via[models.User](authhandler.Authenticate), appmiddleware.Admin{},
		)

		admin.Get("/admin/me", authhandler.Me)
	})

	// Protected routes
	// route.Group(func(route *routing.Router) {
	// 	route.Middleware(
	// 		laravelauth.Via[models.User](authhandler.Authenticate),
	// 	).Get("/me", authhandler.Me)
	// })
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{
		"laravel": laravel.Version,
	})
}
