package services

import (
	"context"
	"errors"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type JWTConfig struct {
	Secret    string
	AccessTTL time.Duration
}

type OTPConfig struct {
	TTL time.Duration
}

type Services struct {
	JWT JWTConfig
	OTP OTPConfig
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{

		JWT: JWTConfig{
			Secret: env.Require("JWT_SECRET"),
			AccessTTL: env.Value(
				"JWT_ACCESS_TTL",
				15*time.Minute,
				parsePositiveDuration,
			),
		},

		OTP: OTPConfig{
			TTL: env.Value(
				"OTP_TTL",
				120*time.Second,
				parsePositiveDuration,
			),
		},
	}
}

func parsePositiveDuration(value string) (time.Duration, error) {
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, errors.New("must be a valid duration, for example 15m")
	}

	if duration <= 0 {
		return 0, errors.New("must be greater than zero")
	}

	return duration, nil
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
