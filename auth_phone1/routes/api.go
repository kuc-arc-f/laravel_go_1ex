package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/ApiAuthPhone"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Post("/register", ApiAuthPhone.Register)
	route.Post("/login", ApiAuthPhone.Login)
	route.Post("/otp/setup", ApiAuthPhone.OtpSetup)
	route.Get("/otp/qrcode", ApiAuthPhone.OtpQRCode)
	route.Post("/otp/verify", ApiAuthPhone.OtpVerify)
}
func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
