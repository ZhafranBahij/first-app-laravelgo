package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/hash"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "roles", Run: roles},
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "roles"); err != nil {
		return err
	}

	// _, err := factories.User.CreateMany(ctx, 10)

	hashedPassword, err := hash.Make(ctx, "kirakira4141")
	if err != nil {
		return err
	}

	_, err = factories.Admin.Create(ctx, func(user *models.User) {
		user.Name = "kirakira4141"
		user.Email = "kirakira4141@gmail.com"
		user.Password = hashedPassword
	})

	return err
}
