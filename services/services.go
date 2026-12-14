package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/bmkg"
)

type Services struct {
	BMKG *bmkg.Client
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		BMKG: bmkg.NewClient(
			env.String("BMKG_DATA_URL", "https://data.bmkg.go.id"),
			env.String("BMKG_API_URL", "https://api.bmkg.go.id"),
		),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
