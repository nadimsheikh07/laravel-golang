package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func permissions(ctx context.Context) error {
	resources := []string{"permissions", "roles", "users", "categories", "products"}
	actions := []string{"view", "create", "update", "delete"}
	for _, resource := range resources {
		for _, action := range actions {
			slug := resource + "." + action
			name := action + " " + resource
			if _, _, err := model.FirstOrCreate[models.Permission](ctx,
				db.Values{"slug": slug},
				db.Values{"name": name},
			); err != nil {
				return err
			}
		}
	}
	for _, permission := range []struct {
		name string
		slug string
	}{
		{name: "Assign roles to users", slug: "users.assign_roles"},
		{name: "Assign permissions to roles", slug: "roles.assign_permissions"},
	} {
		if _, _, err := model.FirstOrCreate[models.Permission](ctx,
			db.Values{"slug": permission.slug},
			db.Values{"name": permission.name},
		); err != nil {
			return err
		}
	}

	return nil
}
