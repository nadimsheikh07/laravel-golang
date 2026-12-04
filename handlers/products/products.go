package products

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/apiquery"
	"app/models"
)

type ProductInput struct {
	CategoryID  int64   `json:"category_id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	PriceCents  int64   `json:"price_cents"`
}

func (f *ProductInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CategoryID, rule.Required, model.Exists[models.Category]()),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(10000)),
		rule.Field(&f.PriceCents, rule.Min(0)),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := apiquery.Read(r)
	if err != nil {
		return web.Fail(err)
	}
	var categoryID int64
	if err := r.QueryInto(&struct {
		CategoryID *int64 `json:"category_id"`
	}{CategoryID: &categoryID}); err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.Product]().With("category")
	if categoryID > 0 {
		query = query.WhereEq("category_id", categoryID)
	}
	products, err := apiquery.Apply(
		query,
		filters,
		[]string{"name", "description"},
		[]string{"id", "name", "price_cents"},
	).CursorPaginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(products.WithQueryString())
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[ProductInput]()
	if err != nil {
		return web.Fail(err)
	}

	product := models.Product{
		CategoryID:  input.CategoryID,
		Name:        input.Name,
		Description: input.Description,
		PriceCents:  input.PriceCents,
	}
	if err := model.Create(r, &product); err != nil {
		return web.Fail(err)
	}
	if err := model.Load(r, &product, "category"); err != nil {
		return web.Fail(err)
	}

	return web.Created(product)
}

func Show(r *web.Request) *web.Response {
	product, err := model.Query[models.Product]().With("category").FromRoute(r, "product")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(product)
}

func Update(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Validate[ProductInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &product, db.Values{
		"category_id": input.CategoryID,
		"name":        input.Name,
		"description": input.Description,
		"price_cents": input.PriceCents,
	}); err != nil {
		return web.Fail(err)
	}
	if err := model.Load(r, &product, "category"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(product)
}

func Destroy(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &product); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
