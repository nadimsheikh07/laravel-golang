package users

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/apiquery"
	"app/models"
	"app/policies"
)

type CreateUserInput struct {
	Name     string  `json:"name"`
	Email    string  `json:"email" transform:"lowercase"`
	Password string  `json:"password"`
	RoleIDs  []int64 `json:"role_ids"`
}

func (f *CreateUserInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
		rule.Field(&f.RoleIDs, rule.Max(100), rule.Each(model.Exists[models.Role]())),
	)
}

type UpdateUserInput struct {
	Name     string                        `json:"name"`
	Email    string                        `json:"email" transform:"lowercase"`
	Password validation.Sometimes[string]  `json:"password"`
	RoleIDs  validation.Sometimes[[]int64] `json:"role_ids"`
}

func (f *UpdateUserInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
		rule.Field(&f.RoleIDs, rule.Max(100), rule.Each(model.Exists[models.Role]())),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := apiquery.Read(r)
	if err != nil {
		return web.Fail(err)
	}
	users, err := apiquery.Apply(
		model.Query[models.User]().With("roles"),
		filters,
		[]string{"name", "email"},
		[]string{"id", "name", "email"},
	).CursorPaginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users.WithQueryString())
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[CreateUserInput]()
	if err != nil {
		return web.Fail(err)
	}
	if len(input.RoleIDs) > 0 {
		if err := auth.Authorize(r, policies.HasPermission(r, "users.assign_roles")); err != nil {
			return web.Fail(err)
		}
	}
	password, err := hash.Make(r, input.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: input.Name, Email: input.Email, Password: password}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &user); err != nil {
			return err
		}
		_, err := model.Sync(ctx, &user, "roles", input.RoleIDs)
		return err
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Abort(http.StatusConflict)
		}
		return web.Fail(err)
	}
	if err := model.Load(r, &user, "roles"); err != nil {
		return web.Fail(err)
	}

	return web.Created(user)
}

func Show(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Load(r, &user, "roles"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}

func Update(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Validate[UpdateUserInput]()
	if err != nil {
		return web.Fail(err)
	}
	duplicate, err := model.Query[models.User]().WhereEq("email", input.Email).WhereNe("id", user.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if duplicate {
		return web.Abort(http.StatusConflict)
	}
	if input.RoleIDs.Present && len(input.RoleIDs.Value) > 0 {
		if err := auth.Authorize(r, policies.HasPermission(r, "users.assign_roles")); err != nil {
			return web.Fail(err)
		}
	}

	values := db.Values{"name": input.Name, "email": input.Email}
	if input.Password.Present {
		password, err := hash.Make(r, input.Password.Value)
		if err != nil {
			return web.Fail(err)
		}
		values["password"] = password
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &user, values); err != nil {
			return err
		}
		if input.RoleIDs.Present {
			_, err := model.Sync(ctx, &user, "roles", input.RoleIDs.Value)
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
	if err := model.Load(r, &user, "roles"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}

func Destroy(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if user.ID == models.CurrentUser(r).ID {
		return web.Abort(http.StatusConflict)
	}
	if err := model.Delete(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func Me(r *web.Request) *web.Response {
	if err := auth.Authenticated(r); err != nil {
		return web.Fail(err)
	}

	return web.JSON(models.CurrentUser(r))
}
