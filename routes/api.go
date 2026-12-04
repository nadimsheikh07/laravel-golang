package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/authapi"
	"app/handlers/categories"
	"app/handlers/permissions"
	"app/handlers/products"
	"app/handlers/roles"
	"app/handlers/users"
	appmiddleware "app/middleware"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Post("/auth/login", authapi.Login).Middleware(authapi.ThrottleLogin())

	authenticated := route.Middleware(auth.Authenticate{})
	authenticated.Get("/auth/me", users.Me)
	authenticated.Post("/auth/logout", authapi.Logout)

	route.Prefix("/open").Group(func(open *routing.Router) {
		open.Get("/categories", categories.Index)
		open.Get("/categories/{category}", categories.Show)
		open.Get("/products", products.Index)
		open.Get("/products/{product}", products.Show)
	})

	admin := route.Prefix("/admin").Middleware(auth.Authenticate{})
	admin.Get("/permissions", permissions.Index).Middleware(appmiddleware.RequirePermission{Slug: "permissions.view"})
	admin.Post("/permissions", permissions.Store).Middleware(appmiddleware.RequirePermission{Slug: "permissions.create"})
	admin.Get("/permissions/{permission}", permissions.Show).Middleware(appmiddleware.RequirePermission{Slug: "permissions.view"})
	admin.Put("/permissions/{permission}", permissions.Update).Middleware(appmiddleware.RequirePermission{Slug: "permissions.update"})
	admin.Delete("/permissions/{permission}", permissions.Destroy).Middleware(appmiddleware.RequirePermission{Slug: "permissions.delete"})

	admin.Get("/roles", roles.Index).Middleware(appmiddleware.RequirePermission{Slug: "roles.view"})
	admin.Post("/roles", roles.Store).Middleware(appmiddleware.RequirePermission{Slug: "roles.create"})
	admin.Get("/roles/{role}", roles.Show).Middleware(appmiddleware.RequirePermission{Slug: "roles.view"})
	admin.Put("/roles/{role}", roles.Update).Middleware(appmiddleware.RequirePermission{Slug: "roles.update"})
	admin.Delete("/roles/{role}", roles.Destroy).Middleware(appmiddleware.RequirePermission{Slug: "roles.delete"})

	admin.Get("/users", users.Index).Middleware(appmiddleware.RequirePermission{Slug: "users.view"})
	admin.Post("/users", users.Store).Middleware(appmiddleware.RequirePermission{Slug: "users.create"})
	admin.Get("/users/{user}", users.Show).Middleware(appmiddleware.RequirePermission{Slug: "users.view"})
	admin.Put("/users/{user}", users.Update).Middleware(appmiddleware.RequirePermission{Slug: "users.update"})
	admin.Delete("/users/{user}", users.Destroy).Middleware(appmiddleware.RequirePermission{Slug: "users.delete"})

	admin.Get("/categories", categories.Index).Middleware(appmiddleware.RequirePermission{Slug: "categories.view"})
	admin.Post("/categories", categories.Store).Middleware(appmiddleware.RequirePermission{Slug: "categories.create"})
	admin.Get("/categories/{category}", categories.Show).Middleware(appmiddleware.RequirePermission{Slug: "categories.view"})
	admin.Put("/categories/{category}", categories.Update).Middleware(appmiddleware.RequirePermission{Slug: "categories.update"})
	admin.Delete("/categories/{category}", categories.Destroy).Middleware(appmiddleware.RequirePermission{Slug: "categories.delete"})

	admin.Get("/products", products.Index).Middleware(appmiddleware.RequirePermission{Slug: "products.view"})
	admin.Post("/products", products.Store).Middleware(appmiddleware.RequirePermission{Slug: "products.create"})
	admin.Get("/products/{product}", products.Show).Middleware(appmiddleware.RequirePermission{Slug: "products.view"})
	admin.Put("/products/{product}", products.Update).Middleware(appmiddleware.RequirePermission{Slug: "products.update"})
	admin.Delete("/products/{product}", products.Destroy).Middleware(appmiddleware.RequirePermission{Slug: "products.delete"})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
