package actions

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/bi"
	"app/models"
	"app/services"
)

const (
	kunciKursGagal    = "kurs:sinkron:gagal"
	kunciKursBerhasil = "kurs:sinkron:berhasil"
	ukuranBatchKurs   = 500

	// Sync runs every weekday, so five days without a successful run covers a long weekend plus a missed run.
	batasSinkronKursUsang = 5 * 24 * time.Hour
	// The longest stretch BI publishes nothing is a Lebaran break of about ten days.
	batasTanggalKursUsangHari = 14
)

func SinkronkanKurs(ctx context.Context, dari, sampai date.Date) error {
	var galatJisdor, galatKurs []error

	if err := sinkronkanJisdor(ctx, dari, sampai); err != nil {
		galatJisdor = append(galatJisdor, fmt.Errorf("jisdor: %w", err))
	}

	for _, mataUang := range bi.MataUang {
		if err := sinkronkanKursTransaksi(ctx, mataUang, dari, sampai); err != nil {
			galatKurs = append(galatKurs, fmt.Errorf("%s: %w", mataUang, err))
		}
	}

	catatSinkronKurs(ctx, errors.Join(galatKurs...))

	return errors.Join(append(galatJisdor, galatKurs...)...)
}

func SinkronkanKursTerjadwal(ctx context.Context) error {
	hariIni := date.Today(ctx)

	return SinkronkanKurs(ctx, hariIni.AddDays(-7), hariIni)
}

// catatSinkronKurs records only the Kurs transaksi outcome, because /api/kurs does not serve JISDOR.
func catatSinkronKurs(ctx context.Context, galat error) {
	if galat != nil {
		_ = cache.Put(ctx, kunciKursGagal, true, 72*time.Hour)

		return
	}

	_ = cache.Forget(ctx, kunciKursGagal)
	_ = cache.Put(ctx, kunciKursBerhasil, date.Now(ctx), 30*24*time.Hour)
}

// kursUsang fails closed: an unreadable cache counts as stale.
func kursUsang(ctx context.Context, terbaru []models.KursTransaksi, diambilPadaTerbaru time.Time) bool {
	if gagal, err := cache.Has(ctx, kunciKursGagal); err != nil || gagal {
		return true
	}

	terakhirBerhasil, ada, err := cache.Get[time.Time](ctx, kunciKursBerhasil)
	if err != nil {
		return true
	}

	if !ada {
		terakhirBerhasil = diambilPadaTerbaru
	}

	if date.Now(ctx).Sub(terakhirBerhasil) > batasSinkronKursUsang {
		return true
	}

	tanggalTerbaru := terbaru[0].Tanggal
	for _, kurs := range terbaru {
		if kurs.Tanggal.After(tanggalTerbaru) {
			tanggalTerbaru = kurs.Tanggal
		}
	}

	return tanggalTerbaru.DaysUntil(date.Today(ctx)) > batasTanggalKursUsangHari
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

func KursTerbaru(ctx context.Context) (Hasil[[]models.KursTransaksi], error) {
	semua, err := db.Select[models.KursTransaksi](ctx, `
		select k.* from kurs_transaksi k
		join (select mata_uang, max(tanggal) as tanggal from kurs_transaksi group by mata_uang) t
			on t.mata_uang = k.mata_uang and t.tanggal = k.tanggal`)
	if err != nil {
		return Hasil[[]models.KursTransaksi]{}, err
	}

	terbaru := semua[:0]
	for _, kurs := range semua {
		if slices.Contains(bi.MataUang, kurs.MataUang) {
			terbaru = append(terbaru, kurs)
		}
	}

	if len(terbaru) == 0 {
		return Hasil[[]models.KursTransaksi]{}, ErrSumberTidakTersedia
	}

	slices.SortFunc(terbaru, func(a, b models.KursTransaksi) int {
		return slices.Index(bi.MataUang, a.MataUang) - slices.Index(bi.MataUang, b.MataUang)
	})

	diambilPada := terbaru[0].DiambilPada
	for _, kurs := range terbaru {
		if kurs.DiambilPada.After(diambilPada) {
			diambilPada = kurs.DiambilPada
		}
	}

	return Hasil[[]models.KursTransaksi]{Data: terbaru, Usang: kursUsang(ctx, terbaru, diambilPada), DiambilPada: diambilPada}, nil
}
