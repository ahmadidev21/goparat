package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

func stringPtr(value string) *string {
	return &value
}

var User = factory.New(func(fake *factory.Faker) models.User {
	now := fake.Now()
	return models.User{
		Name:       stringPtr(fake.Name()),
		Email:      stringPtr(fake.Unique().Email()),
		VerifiedAt: &now,
		Password:   fake.Password(),
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.VerifiedAt = nil
}
