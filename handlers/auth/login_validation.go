package auth

import (
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type LoginRequest struct {
	Email    *string `json:"email"`
	Mobile   *string `json:"mobile"`
	Password string  `json:"password"`
}

func (f *LoginRequest) Rules() validation.Rules {
	emailProvided := f.Email != nil && strings.TrimSpace(*f.Email) != ""
	mobileProvided := f.Mobile != nil && strings.TrimSpace(*f.Mobile) != ""

	return validation.For(f,
		rule.Field(&f.Email,
			rule.Email,
			rule.Max(100),
			rule.When(!mobileProvided, rule.Required),
			rule.When(mobileProvided, rule.Prohibited),
		),

		rule.Field(&f.Mobile,
			rule.Regex(`^(0098|\+?98|0)9\d{9}$`),
			rule.When(!emailProvided, rule.Required),
			rule.When(emailProvided, rule.Prohibited),
		),

		rule.Field(&f.Password,
			rule.Required,
			rule.Min(8),
		),
	)
}
