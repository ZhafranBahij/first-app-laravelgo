package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var rolePermissions = map[string][]string{
	models.RoleAdmin: {
		models.PermissionCreatePosts,
		models.PermissionUpdateOwnPosts,
		models.PermissionUpdateAnyPosts,
		models.PermissionDeleteOwnPosts,
		models.PermissionDeleteAnyPosts,
	},
	models.RoleAuthor: {
		models.PermissionCreatePosts,
		models.PermissionUpdateOwnPosts,
		models.PermissionDeleteOwnPosts,
	},
}

func roles(ctx context.Context) error {
	for roleName, permissionNames := range rolePermissions {
		role, _, err := model.FirstOrCreate[models.Role](ctx, db.Values{"name": roleName}, nil)
		if err != nil {
			return err
		}

		permissionIDs := make([]int64, 0, len(permissionNames))
		for _, permissionName := range permissionNames {
			permission, _, err := model.FirstOrCreate[models.Permission](ctx, db.Values{"name": permissionName}, nil)
			if err != nil {
				return err
			}

			permissionIDs = append(permissionIDs, permission.ID)
		}

		if _, err := model.Sync(ctx, &role, "permissions", permissionIDs); err != nil {
			return err
		}
	}

	return nil
}
