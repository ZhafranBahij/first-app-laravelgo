package factories

import (
	"context"

	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
	}
})

var Author = User.AfterCreating(withRole(models.RoleAuthor))

var Admin = User.AfterCreating(withRole(models.RoleAdmin))

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

// Roles come from the roles seeder rather than being created here, so tests exercise the real permission sets.
func withRole(name string) func(context.Context, *models.User) error {
	return func(ctx context.Context, user *models.User) error {
		role, err := model.Query[models.Role]().WhereEq("name", name).Sole(ctx)
		if err != nil {
			return err
		}

		return model.Attach(ctx, user, "roles", role)
	}
}
