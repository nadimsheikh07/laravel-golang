package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/authapi"
	"app/handlers/users"
)

func Auth(route *routing.Router) {
	authRoutes := route.Prefix("/auth")
	authRoutes.Post("/login", authapi.Login).Middleware(authapi.ThrottleLogin())

	authenticated := authRoutes.Middleware(auth.Authenticate{})
	authenticated.Get("/me", users.Me)
	authenticated.Post("/logout", authapi.Logout)
}
