package middleware

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/policies"
)

type RequirePermission struct {
	Slug string
}

func (m RequirePermission) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, policies.HasPermission(r, m.Slug)); err != nil {
		return web.Fail(err)
	}

	return next(r)
}
