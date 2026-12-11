package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	//"app/handlers/ApiRegister"
	"app/handlers/ApiMailAuth"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Post("/register", ApiMailAuth.Add)
	route.Post("/login", ApiMailAuth.Login)
	route.Post("/login/verify", ApiMailAuth.LoginVerify)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
