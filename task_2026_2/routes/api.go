package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/ApiChatThread"
	"app/handlers/ApiChatPost"
	"app/handlers/ApiChat"
	"app/handlers/ApiTaskItem"
	"app/handlers/ApiProject"
	"app/handlers/ApiUserAuth"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Post("/register", ApiUserAuth.Add)
	route.Post("/login", ApiUserAuth.Login)
	route.Post("/project_add", ApiProject.Add)
	route.Post("/project_list", ApiProject.List)
	route.Post("/task_item_add", ApiTaskItem.Add)
	route.Post("/task_item_list", ApiTaskItem.List)
	route.Post("/task_item_delete", ApiTaskItem.Delete)
	route.Post("/task_item_update", ApiTaskItem.Update)
	route.Post("/chat_add", ApiChat.Add)
	route.Post("/chat_list", ApiChat.List)
	route.Post("/chat_post_add", ApiChatPost.Add)
	route.Post("/chat_post_list", ApiChatPost.List)
	route.Post("/chat_post_delete", ApiChatPost.Delete)
	route.Post("/chat_thread_add", ApiChatThread.Add)
	route.Post("/chat_thread_list", ApiChatThread.List)
	route.Post("/chat_thread_delete", ApiChatThread.Delete)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
