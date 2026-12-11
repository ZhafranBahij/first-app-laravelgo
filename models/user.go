package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Roles []Role `json:"roles,omitzero" model:"belongs_to_many"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (user User) HasPermission(ctx context.Context, name string) (bool, error) {
	return model.Query[Permission]().
		WhereEq("name", name).
		WhereRelationEq("roles.users", "users.id", user.ID).
		Exists(ctx)
}
