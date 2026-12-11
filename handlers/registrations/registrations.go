package registrations

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Register struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (form *Register) Rules() validation.Rules {
	return validation.For(form,
		rule.Field(&form.Name, rule.Required, rule.Max(255)),
		rule.Field(&form.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&form.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Register", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Register]()
	if err != nil {
		return web.Fail(err)
	}

	hashedPassword, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: hashedPassword}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &user); err != nil {
			return err
		}

		author, err := model.Query[models.Role]().WhereEq("name", models.RoleAuthor).Sole(ctx)
		if err != nil {
			return err
		}

		return model.Attach(ctx, &user, "roles", author)
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Your account has been created.")

	return web.RedirectRoute("posts.index")
}
