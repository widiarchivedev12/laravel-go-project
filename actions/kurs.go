package actions

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/bi"
	"app/services"
)

const (
	kunciKursGagal  = "kurs:sinkron:gagal"
	ukuranBatchKurs = 500
)

func SinkronkanKurs(ctx context.Context, dari, sampai date.Date) error {
	var galat []error

	if err := sinkronkanJisdor(ctx, dari, sampai); err != nil {
		galat = append(galat, fmt.Errorf("jisdor: %w", err))
	}

	for _, mataUang := range bi.MataUang {
		if err := sinkronkanKursTransaksi(ctx, mataUang, dari, sampai); err != nil {
			galat = append(galat, fmt.Errorf("%s: %w", mataUang, err))
		}
	}

	return errors.Join(galat...)
}

func SinkronkanKursTerjadwal(ctx context.Context) error {
	hariIni := date.Today(ctx)

	if err := SinkronkanKurs(ctx, hariIni.AddDays(-7), hariIni); err != nil {
		_ = cache.Put(ctx, kunciKursGagal, true, 72*time.Hour)

		return err
	}

	return cache.Forget(ctx, kunciKursGagal)
}

func sinkronkanJisdor(ctx context.Context, dari, sampai date.Date) error {
	baris, err := services.From(ctx).BI.Jisdor(ctx, dari, sampai)
	if err != nil {
		return err
	}

	sekarang := date.Now(ctx)
	for i := range baris {
		baris[i].DiambilPada = sekarang
	}

	for batch := range slices.Chunk(baris, ukuranBatchKurs) {
		if _, err := model.Upsert(ctx, batch, []string{"tanggal"}, "nilai", "diambil_pada"); err != nil {
			return err
		}
	}

	return nil
}

func sinkronkanKursTransaksi(ctx context.Context, mataUang string, dari, sampai date.Date) error {
	baris, err := services.From(ctx).BI.KursTransaksi(ctx, mataUang, dari, sampai)
	if err != nil {
		return err
	}

	sekarang := date.Now(ctx)
	for i := range baris {
		baris[i].DiambilPada = sekarang
	}

	for batch := range slices.Chunk(baris, ukuranBatchKurs) {
		if _, err := model.Upsert(ctx, batch, []string{"mata_uang", "tanggal"}, "nominal", "beli", "jual", "diambil_pada"); err != nil {
			return err
		}
	}

	return nil
}
