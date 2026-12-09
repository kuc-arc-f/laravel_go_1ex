package test1

import (
	laravel "go.laravel.com"
	//"go.laravel.com/config"
	//"go.laravel.com/routing"
	"go.laravel.com/web"
)

func ApiTest1(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel-ApiTest1-Invoke": laravel.Version})
}
