package policies

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"

	"app/models"
)

func HasPermission(ctx context.Context, slug string) auth.Ability[models.User] {
	return func(user *models.User) error {
		allowed, err := db.Table("role_user").
			Join("permission_role", "permission_role.role_id", "=", "role_user.role_id").
			Join("permissions", "permissions.id", "=", "permission_role.permission_id").
			WhereEq("role_user.user_id", user.ID).
			WhereEq("permissions.slug", slug).
			Exists(ctx)
		if err != nil {
			return err
		}

		return auth.Allow(allowed)
	}
}
