package roles

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type RoleInput struct {
	Name string `json:"name"`
}

func (f *RoleInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	roles, err := model.Query[models.Role]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(roles)
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[RoleInput]()
	if err != nil {
		return web.Fail(err)
	}

	role := models.Role{Name: input.Name}
	if err := model.Create(r, &role); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Abort(http.StatusConflict)
		}
		return web.Fail(err)
	}

	return web.Created(role)
}

func Show(r *web.Request) *web.Response {
	role, err := model.FromRoute[models.Role](r, "role")
	if err != nil {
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

	if err := model.Update(r, &role, db.Values{"name": input.Name}); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Abort(http.StatusConflict)
		}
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
