package feature_test

import (
	"testing"

	"app/models"
	"app/tests"
)

func TestCatalogAPIIsPublicAndCursorSearchable(t *testing.T) {
	client := tests.New(t)
	loginDemoAdmin(t, client)

	category := client.PostJSON("/api/admin/categories", map[string]string{
		"name": "Beverages",
		"slug": "beverages",
	}).AssertCreated().JSON[models.Category]()
	first := client.PostJSON("/api/admin/products", map[string]any{
		"category_id": category.ID,
		"name":        "Coffee beans",
		"description": "Whole bean coffee",
		"price_cents": 1200,
	}).AssertCreated().JSON[models.Product]()
	client.PostJSON("/api/admin/products", map[string]any{
		"category_id": category.ID,
		"name":        "Coffee pods",
		"description": "Single serve coffee",
		"price_cents": 800,
	}).AssertCreated()

	client.GetJSON("/api/open/categories?search=bever&per_page=1&sort=name").
		AssertOK().AssertJSONFragment(map[string]any{"id": category.ID, "name": "Beverages"})
	client.GetJSON("/api/open/products?search=coffee&category_id="+idPath(category.ID)+"&per_page=1&sort=price_cents&direction=desc").
		AssertOK().AssertJSONFragment(map[string]any{"id": first.ID, "name": "Coffee beans"}).
		AssertJSONPathWhere("next_page_url", func(next string) bool { return next != "" })
	client.GetJSON("/api/open/products/" + idPath(first.ID)).AssertOK().AssertJSONFragment(map[string]any{
		"name":        "Coffee beans",
		"category_id": category.ID,
	})
}
