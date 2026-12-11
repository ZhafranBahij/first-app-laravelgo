package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Post struct {
	ID          int64     `json:"id"`
	UserID      *int64    `json:"user_id"`
	Title       string    `json:"title"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func UpdatePost(post *Post) auth.GuestAbility[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(canManagePost(user, post))
	}
}

func DeletePost(post *Post) auth.GuestAbility[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(canManagePost(user, post))
	}
}

// Guest posts have no owner, so anyone may manage them...
func canManagePost(user *User, post *Post) bool {
	if post.UserID == nil {
		return true
	}

	return user != nil && user.ID == *post.UserID
}
