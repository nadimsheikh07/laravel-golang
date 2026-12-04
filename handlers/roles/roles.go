package roles

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/apiquery"
	"app/models"
	"app/policies"
)

type RoleInput struct {
	Name          string                        `json:"name"`
	PermissionIDs validation.Sometimes[[]int64] `json:"permission_ids"`
}

func (f *RoleInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.PermissionIDs, rule.Max(100), rule.Each(model.Exists[models.Permission]())),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := apiquery.Read(r)
	if err != nil {
		return web.Fail(err)
	}
	roles, err := apiquery.Apply(
		model.Query[models.Role]().With("permissions"),
		filters,
		[]string{"name"},
		[]string{"id", "name"},
	).CursorPaginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(roles.WithQueryString())
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[RoleInput]()
	if err != nil {
		return web.Fail(err)
	}
	if input.PermissionIDs.Present && len(input.PermissionIDs.Value) > 0 {
		if err := auth.Authorize(r, policies.HasPermission(r, "roles.assign_permissions")); err != nil {
			return web.Fail(err)
		}
	}

	role := models.Role{Name: input.Name}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &role); err != nil {
			return err
		}
		if input.PermissionIDs.Present {
			_, err := model.Sync(ctx, &role, "permissions", input.PermissionIDs.Value)
			return err
		}
		return nil
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Abort(http.StatusConflict)
		}
		return web.Fail(err)
	}
	if err := model.Load(r, &role, "permissions"); err != nil {
		return web.Fail(err)
	}

	return web.Created(role)
}

func Show(r *web.Request) *web.Response {
	role, err := model.FromRoute[models.Role](r, "role")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &role, "permissions"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(role)
}

func Update(r *web.Request) *web.Response {
	role, err := model.FromRoute[models.Role](r, "role")
	if err != nil {
		return web.Fail(err)
	}

	input, err := r.Validate[RoleInput]()
	if err != nil {
		return web.Fail(err)
	}
	if input.PermissionIDs.Present && len(input.PermissionIDs.Value) > 0 {
		if err := auth.Authorize(r, policies.HasPermission(r, "roles.assign_permissions")); err != nil {
			return web.Fail(err)
		}
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &role, db.Values{"name": input.Name}); err != nil {
			return err
		}
		if input.PermissionIDs.Present {
			_, err := model.Sync(ctx, &role, "permissions", input.PermissionIDs.Value)
			return err
		}
		return nil
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Abort(http.StatusConflict)
		}
		return web.Fail(err)
	}
	if err := model.Load(r, &role, "permissions"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(role)
}

func Destroy(r *web.Request) *web.Response {
	role, err := model.FromRoute[models.Role](r, "role")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &role); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
