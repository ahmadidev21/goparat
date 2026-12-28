package registrations

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type ResendVerificationCodeRequest struct {
	Email  *string `json:"email" transform:"lowercase"`
	Mobile *string `json:"mobile"`
}

func (f *ResendVerificationCodeRequest) Rules() validation.Rules {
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
	)
}
