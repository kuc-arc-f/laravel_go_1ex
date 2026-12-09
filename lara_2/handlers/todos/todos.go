package todos

import (
	laravel "go.laravel.com"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("todos", inertia.Props{"laravelVersion": laravel.Version})
}
