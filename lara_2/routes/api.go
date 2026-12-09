package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/test1"
	"app/handlers/ApiTest1"
	"app/handlers/ApiTodos"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Get("/test1_version", test1.ApiTest1)
	route.Get("/api_test1", ApiTest1.Test1)
	route.Post("/api_test2", ApiTest1.Test2)
	route.Post("/todo_add", ApiTodos.Add)
	route.Post("/todo_select", ApiTodos.List)
	route.Post("/todo_delete", ApiTodos.Delete)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
