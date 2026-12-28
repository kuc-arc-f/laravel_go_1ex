package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/chat"
	"app/handlers/chat_list"
	"app/handlers/task_item"
	"app/handlers/project"
	"app/handlers/login"
	"app/handlers/signup"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/signup", signup.Show)
	route.Get("/login", login.Show)
	route.Get("/project", project.Show)
	route.Get("/task_item", task_item.Show)
	route.Get("/chat_list", chat_list.Show)
	route.Get("/chat", chat.Show)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
