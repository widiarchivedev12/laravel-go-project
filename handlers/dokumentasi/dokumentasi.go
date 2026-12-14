package dokumentasi

import (
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Dokumentasi", inertia.Props{
		"nama":    "API Publik",
		"baseUrl": config.From(r).App.URL,
	})
}
