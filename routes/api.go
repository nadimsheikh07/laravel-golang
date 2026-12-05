package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/categories"
	"app/handlers/products"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	Auth(route)
	Admin(route)

	route.Prefix("/product").Group(func(product *routing.Router) {
		product.Get("/categories", categories.Index)
		product.Get("/categories/{category}", categories.Show)
		product.Get("/products", products.Index)
		product.Get("/products/{product}", products.Show)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
