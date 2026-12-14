package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/cuaca"
	"app/handlers/gempa"
	"app/handlers/gempa/terbaru"
	"app/handlers/wilayah"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Get("/wilayah", wilayah.Index)
	route.Get("/cuaca/{kode}", cuaca.Show)
	route.Get("/gempa", gempa.Index)
	route.Get("/gempa/terbaru", terbaru.Show)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
