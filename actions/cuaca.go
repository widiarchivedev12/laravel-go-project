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

func Cuaca(ctx context.Context, wilayah models.Wilayah) (Hasil[models.PrakiraanCuaca], error) {
	kunci := "cuaca:" + wilayah.Kode
	if barusajaGagal(ctx, kunci) {
		return cuacaUsang(ctx, wilayah.Kode)
	}

	hasil, err := cache.Remember(ctx, kunci, 10*time.Minute, func(ctx context.Context) (Hasil[models.PrakiraanCuaca], error) {
		return ambilCuaca(ctx, wilayah.Kode)
	})
	if err == nil {
		return hasil, nil
	}

	catatGagal(ctx, kunci)

	return cuacaUsang(ctx, wilayah.Kode)
}

func ambilCuaca(ctx context.Context, kode string) (Hasil[models.PrakiraanCuaca], error) {
	prakiraan, err := services.From(ctx).BMKG.Cuaca(ctx, kode)
	if err != nil {
		return Hasil[models.PrakiraanCuaca]{}, err
	}

	snapshot := models.SnapshotCuaca{
		KodeWilayah: kode,
		Data:        db.JSON[models.PrakiraanCuaca]{V: prakiraan},
		DiambilPada: date.Now(ctx).UTC(),
	}
	if err := model.Create(ctx, &snapshot); err != nil {
		return Hasil[models.PrakiraanCuaca]{}, err
	}

	return Hasil[models.PrakiraanCuaca]{Data: prakiraan, DiambilPada: snapshot.DiambilPada}, nil
}

func cuacaUsang(ctx context.Context, kode string) (Hasil[models.PrakiraanCuaca], error) {
	snapshot, err := model.Query[models.SnapshotCuaca]().
		WhereEq("kode_wilayah", kode).
		OrderByDesc("diambil_pada").
		First(ctx)
	if _, notFound := errors.AsType[*db.NotFoundError](err); notFound {
		return Hasil[models.PrakiraanCuaca]{}, ErrSumberTidakTersedia
	}

	if err != nil {
		return Hasil[models.PrakiraanCuaca]{}, err
	}

	return Hasil[models.PrakiraanCuaca]{Data: snapshot.Data.V, Usang: true, DiambilPada: snapshot.DiambilPada}, nil
}
