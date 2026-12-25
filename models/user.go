package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type User struct {
	model.Model

	ID                    int64      `json:"id"`
	Mobile                *string    `json:"mobile"`
	Email                 *string    `json:"email"`
	Name                  *string    `json:"name"`
	Password              string     `json:"-"`
	Type                  string     `json:"type" db:",default"`
	Avatar                *string    `json:"avatar"`
	Website               *string    `json:"website"`
	VerifyCode            *string    `json:"-"`
	VerificationExpiresAt *time.Time `json:"-"`
	VerifiedAt            *time.Time `json:"verified_at"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
	DeletedAt             *time.Time `json:"-"`
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	return ""
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
