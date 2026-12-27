package models

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// UserProvider customizes how users are found during authentication.
type UserProvider struct {
	auth.ModelUsers[User]
}

// Ensure UserProvider implements auth.Users.
var _ auth.Users[User] = UserProvider{}

// FindForLogin finds a user by email or mobile.
func (p UserProvider) FindForLogin(ctx context.Context, login string) (*User, error) {
	var (
		user User
		err  error
	)

	login = strings.TrimSpace(login)

	if strings.Contains(login, "@") {
		// Email login
		user, err = model.Query[User]().
			WhereEq("email", strings.ToLower(login)).
			First(ctx)
	} else {
		// Mobile login
		// The login value must already be normalized.
		user, err = model.Query[User]().
			WhereEq("mobile", login).
			First(ctx)
	}

	if db.IsNotFound(err) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &user, nil
}
