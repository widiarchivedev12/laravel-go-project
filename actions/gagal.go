package actions

import (
	"context"
	"time"

	"go.laravel.com/cache"
)

const jedaSetelahGagal = 30 * time.Second

func barusajaGagal(ctx context.Context, kunci string) bool {
	ada, err := cache.Has(ctx, kunci+":gagal")

	return err == nil && ada
}

func catatGagal(ctx context.Context, kunci string) {
	_ = cache.Put(ctx, kunci+":gagal", true, jedaSetelahGagal)
}
