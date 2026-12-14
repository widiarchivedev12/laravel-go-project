package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

func SinkronkanGempa(ctx context.Context) (models.Gempa, error) {
	baru, err := services.From(ctx).BMKG.GempaTerbaru(ctx)
	if err != nil {
		return models.Gempa{}, err
	}

	gempa, _, err := model.FirstOrCreate[models.Gempa](ctx,
		db.Values{"terjadi_pada": baru.TerjadiPada, "lintang": baru.Lintang, "bujur": baru.Bujur},
		db.Values{
			"magnitudo":    baru.Magnitudo,
			"kedalaman_km": baru.KedalamanKm,
			"lokasi":       baru.Lokasi,
			"potensi":      baru.Potensi,
			"dirasakan":    baru.Dirasakan,
			"diambil_pada": date.Now(ctx),
		},
	)

	return gempa, err
}
