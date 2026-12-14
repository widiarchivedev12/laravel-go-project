package actions

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

type Hasil[T any] struct {
	Data        T         `json:"data"`
	Usang       bool      `json:"usang"`
	DiambilPada time.Time `json:"diambil_pada"`
}

var ErrSumberTidakTersedia = errors.New("sumber tidak tersedia dan belum ada snapshot")

func GempaTerbaru(ctx context.Context) (Hasil[models.Gempa], error) {
	if barusajaGagal(ctx, "gempa:terbaru") {
		return gempaUsang(ctx)
	}

	hasil, err := cache.Remember(ctx, "gempa:terbaru", time.Minute, func(ctx context.Context) (Hasil[models.Gempa], error) {
		gempa, err := SinkronkanGempa(ctx)
		if err != nil {
			return Hasil[models.Gempa]{}, err
		}

		return Hasil[models.Gempa]{Data: gempa, DiambilPada: date.Now(ctx).UTC()}, nil
	})
	if err == nil {
		return hasil, nil
	}

	catatGagal(ctx, "gempa:terbaru")

	return gempaUsang(ctx)
}

func gempaUsang(ctx context.Context) (Hasil[models.Gempa], error) {
	gempa, err := model.Query[models.Gempa]().OrderByDesc("terjadi_pada").First(ctx)
	if _, notFound := errors.AsType[*db.NotFoundError](err); notFound {
		return Hasil[models.Gempa]{}, ErrSumberTidakTersedia
	}

	if err != nil {
		return Hasil[models.Gempa]{}, err
	}

	return Hasil[models.Gempa]{Data: gempa, Usang: true, DiambilPada: gempa.DiambilPada}, nil
}

func SinkronkanGempa(ctx context.Context) (models.Gempa, error) {
	baru, err := services.From(ctx).BMKG.GempaTerbaru(ctx)
	if err != nil {
		return models.Gempa{}, err
	}

	gempa, _, err := model.UpdateOrCreate[models.Gempa](ctx,
		db.Values{"terjadi_pada": baru.TerjadiPada},
		db.Values{
			"lintang":      baru.Lintang,
			"bujur":        baru.Bujur,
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
