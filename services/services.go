package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/bi"
	"app/bmkg"
)

type Services struct {
	BMKG *bmkg.Client
	BI   *bi.Client
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		BMKG: bmkg.NewClient(
			env.String("BMKG_DATA_URL", "https://data.bmkg.go.id"),
			env.String("BMKG_API_URL", "https://api.bmkg.go.id"),
		),
		BI: bi.NewClient(
			env.String("BI_URL", "https://www.bi.go.id/biwebservice"),
			env.String("BI_USER_AGENT", "Mozilla/5.0 (compatible; api-publik/1.0)"),
		),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
