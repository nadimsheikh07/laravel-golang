package permissions

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/apiquery"
	"app/models"
)

type PermissionInput struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func (f *PermissionInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Slug, rule.Required, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := apiquery.Read(r)
	if err != nil {
		return web.Fail(err)
	}
	permissions, err := apiquery.Apply(
		model.Query[models.Permission](),
		filters,
		[]string{"name", "slug"},
		[]string{"id", "name", "slug"},
	).CursorPaginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(permissions.WithQueryString())
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[PermissionInput]()
	if err != nil {
		return web.Fail(err)
	}

	permission := models.Permission{Name: input.Name, Slug: input.Slug}
	if err := model.Create(r, &permission); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Abort(http.StatusConflict)
		}
		return web.Fail(err)
	}

	return web.Created(permission)
}

func Show(r *web.Request) *web.Response {
	permission, err := model.FromRoute[models.Permission](r, "permission")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(permission)
}

func Update(r *web.Request) *web.Response {
	permission, err := model.FromRoute[models.Permission](r, "permission")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Validate[PermissionInput]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &permission, db.Values{"name": input.Name, "slug": input.Slug}); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Abort(http.StatusConflict)
		}
		return web.Fail(err)
	}

	return web.JSON(permission)
}

func Destroy(r *web.Request) *web.Response {
	permission, err := model.FromRoute[models.Permission](r, "permission")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &permission); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
