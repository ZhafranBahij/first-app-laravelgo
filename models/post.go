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

func CreatePost() auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		permitted, err := user.HasPermission(ctx, PermissionCreatePosts)
		if err != nil {
			return err
		}

		return auth.Allow(permitted)
	}
}

func UpdatePost(post *Post) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return authorizePostManagement(ctx, user, post, PermissionUpdateOwnPosts, PermissionUpdateAnyPosts)
	}
}

func DeletePost(post *Post) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return authorizePostManagement(ctx, user, post, PermissionDeleteOwnPosts, PermissionDeleteAnyPosts)
	}
}

// Ownerless guest posts are treated like anyone else's post, so only the "any" permission covers them.
func authorizePostManagement(ctx context.Context, user *User, post *Post, ownPermission, anyPermission string) error {
	if post.UserID != nil && *post.UserID == user.ID {
		permitted, err := user.HasPermission(ctx, ownPermission)
		if err != nil || permitted {
			return err
		}
	}

	permitted, err := user.HasPermission(ctx, anyPermission)
	if err != nil {
		return err
	}

	return auth.Allow(permitted)
}
