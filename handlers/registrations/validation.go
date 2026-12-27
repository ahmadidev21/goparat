package registrations

import (
	"strings"

	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// Register contains the data required to create a new user.
type Register struct {
	Name                 *string `json:"name"`
	Email                *string `json:"email" transform:"lowercase"`
	Mobile               *string `json:"mobile"`
	Password             string  `json:"password"`
	PasswordConfirmation string  `json:"password_confirmation"`
}

// Rules defines the validation rules for user registration.
func (f *Register) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Max(100),
		),

		rule.Field(&f.Email,
			rule.Bail,
			rule.Email,
			rule.Max(100),
		),

		rule.Field(&f.Mobile,
			rule.Bail,
			rule.Regex(`^(0098|\+?98|0)9\d{9}$`),
		),

		rule.Field(&f.Password,
			rule.Required,
			rule.Min(8),
			hash.Password,
			rule.Confirmed,
		),
	)
}

// NormalizeMobile converts Iranian mobile numbers to +98 format.
func NormalizeMobile(value string) string {
	value = strings.TrimSpace(value)

	if len(value) < 10 {
		return value
	}

	return "+98" + value[len(value)-10:]
}
