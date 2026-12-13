package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/mail_verify"
	"app/handlers/setup_start"
	"app/handlers/login"
	"app/handlers/signup"
	"app/handlers/home"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show)
  route.Get("/signup", signup.Show)
  route.Get("/setup_start", setup_start.Show)
  route.Get("/login", login.Show)
  route.Get("/mail_verify", mail_verify.Show)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
