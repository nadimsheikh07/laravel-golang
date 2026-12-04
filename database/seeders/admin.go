package seeders

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

func admin(ctx context.Context) error {
	if config.From(ctx).App.Env == config.Production {
		return nil
	}

	password, err := hash.Make(ctx, "ChangeMe123!")
	if err != nil {
		return err
	}
	user, _, err := model.FirstOrCreate[models.User](ctx,
		db.Values{"email": "admin@example.test"},
		db.Values{"name": "Demo Administrator", "password": password},
	)
	if err != nil {
		return err
	}

	role, err := model.Query[models.Role]().WhereEq("name", "admin").First(ctx)
	if err != nil {
		return err
	}
	permissionIDs, err := model.Query[models.Permission]().Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}
	if _, err := model.Sync(ctx, &role, "permissions", permissionIDs); err != nil {
		return err
	}
	_, err = model.Sync(ctx, &user, "roles", []int64{role.ID})

	return err
}
