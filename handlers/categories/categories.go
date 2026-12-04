package categories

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

type CategoryInput struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func (f *CategoryInput) Rules() validation.Rules {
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
	categories, err := apiquery.Apply(
		model.Query[models.Category](),
		filters,
		[]string{"name", "slug"},
		[]string{"id", "name", "slug"},
	).CursorPaginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(categories.WithQueryString())
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[CategoryInput]()
	if err != nil {
		return web.Fail(err)
	}

	category := models.Category{Name: input.Name, Slug: input.Slug}
	if err := model.Create(r, &category); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Abort(http.StatusConflict)
		}
		return web.Fail(err)
	}

	return web.Created(category)
}

func Show(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(category)
}

func Update(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r, "category")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Validate[CategoryInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &category, db.Values{"name": input.Name, "slug": input.Slug}); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Abort(http.StatusConflict)
		}
		return web.Fail(err)
	}

	return web.JSON(category)
}

func Destroy(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r, "category")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &category); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
