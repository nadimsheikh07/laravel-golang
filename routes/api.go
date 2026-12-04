package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/roles"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Get("/roles", roles.Index)
	route.Post("/roles", roles.Store)
	route.Get("/roles/{role}", roles.Show)
	route.Put("/roles/{role}", roles.Update)
	route.Delete("/roles/{role}", roles.Destroy)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
