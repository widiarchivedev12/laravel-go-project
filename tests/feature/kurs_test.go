package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func buatJisdor(t *testing.T, client *laraveltest.Client, teksTanggal string) {
	t.Helper()

	_, err := factories.Jisdor.Create(client.Context(), func(j *models.Jisdor) {
		j.Tanggal = tanggal(t, teksTanggal)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func buatKursTransaksi(t *testing.T, client *laraveltest.Client, mataUang, teksTanggal, beli string, nominal int64) {
	t.Helper()

	_, err := factories.KursTransaksi.Create(client.Context(), func(k *models.KursTransaksi) {
		k.MataUang = mataUang
		k.Tanggal = tanggal(t, teksTanggal)
		k.Nominal = nominal
		k.Beli = numeric.MustParse(beli)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestJisdorBerpaginasiTerbaruDulu(t *testing.T) {
	client := tests.New(t)

	for i := range 20 {
		buatJisdor(t, client, fmt.Sprintf("2026-11-%02d", i+1))
	}

	client.GetJSON("/api/jisdor").
		AssertOK().
		AssertJSONPath("sumber.nama", "Bank Indonesia").
		AssertJSONCount("data.data", 15).
		AssertJSONPath("data.data.0.tanggal", "2026-11-20").
		AssertJSONPath("data.data.0.nilai", "18421.00").
		AssertJSONMissingPath("data.data.0.id")

	client.GetJSON("/api/jisdor?page=2").
		AssertOK().
		AssertJSONCount("data.data", 5).
		AssertJSONPath("data.data.4.tanggal", "2026-11-01")
}

func TestKursTerbaruMemuatTanggalTerakhirPerMataUang(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC))
	buatKursTransaksi(t, client, "EUR", "2026-12-10", "19813.85", 1)
	buatKursTransaksi(t, client, "USD", "2026-12-11", "18323.00", 1)
	buatKursTransaksi(t, client, "USD", "2026-12-14", "18330.88", 1)

	client.GetJSON("/api/kurs").
		AssertOK().
		AssertJSONPath("sumber.nama", "Bank Indonesia").
		AssertJSONPath("usang", false).
		AssertJSONCount("data", 2).
		AssertJSONPath("data.0.mata_uang", "USD").
		AssertJSONPath("data.0.tanggal", "2026-12-14").
		AssertJSONPath("data.0.beli", "18330.88").
		AssertJSONPath("data.1.mata_uang", "EUR").
		AssertJSONPath("data.1.tanggal", "2026-12-10").
		AssertJSONPathWhere("diambil_pada", func(s string) bool { return s != "" })
}

func TestKursTerbaruMengirimNominalApaAdanya(t *testing.T) {
	client := tests.New(t)
	buatKursTransaksi(t, client, "JPY", "2026-12-14", "11367.99", 100)

	client.GetJSON("/api/kurs").
		AssertOK().
		AssertJSONPath("data.0.mata_uang", "JPY").
		AssertJSONPath("data.0.nominal", 100).
		AssertJSONPath("data.0.beli", "11367.99")
}

func TestKursTerbaruUsangSaatSinkronTerakhirGagal(t *testing.T) {
	client := tests.New(t)
	buatKursTransaksi(t, client, "USD", "2026-12-14", "18330.88", 1)

	if err := cache.Put(client.Context(), "kurs:sinkron:gagal", true, time.Hour); err != nil {
		t.Fatal(err)
	}

	client.GetJSON("/api/kurs").AssertOK().AssertJSONPath("usang", true).AssertJSONPath("data.0.mata_uang", "USD")
}

func TestKursTerbaruTanpaDataMengembalikan503(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/kurs").AssertServiceUnavailable()
}

func TestRiwayatKursSatuMataUangBerpaginasi(t *testing.T) {
	client := tests.New(t)

	for i := range 20 {
		buatKursTransaksi(t, client, "USD", fmt.Sprintf("2026-11-%02d", i+1), "18330.88", 1)
	}

	buatKursTransaksi(t, client, "EUR", "2026-12-01", "19813.85", 1)

	client.GetJSON("/api/kurs/usd").
		AssertOK().
		AssertJSONPath("sumber.nama", "Bank Indonesia").
		AssertJSONCount("data.data", 15).
		AssertJSONPath("data.data.0.tanggal", "2026-11-20").
		AssertJSONMissing(map[string]any{"mata_uang": "EUR"})

	client.GetJSON("/api/kurs/USD?page=2").AssertOK().AssertJSONCount("data.data", 5)
}

func TestRiwayatKursFilterTanggal(t *testing.T) {
	client := tests.New(t)

	for i := range 14 {
		buatKursTransaksi(t, client, "USD", fmt.Sprintf("2026-12-%02d", i+1), "18330.88", 1)
	}

	client.GetJSON("/api/kurs/usd?dari=2026-12-05&sampai=2026-12-10").
		AssertOK().
		AssertJSONCount("data.data", 6).
		AssertJSONPath("data.data.0.tanggal", "2026-12-10").
		AssertJSONPath("data.data.5.tanggal", "2026-12-05")

	client.GetJSON("/api/kurs/usd?dari=2026-12-13").AssertOK().AssertJSONCount("data.data", 2)
	client.GetJSON("/api/kurs/usd?sampai=2026-12-02").AssertOK().AssertJSONCount("data.data", 2)
}

func TestRiwayatKursMenolakMataUangTidakDikenalTanpaMemanggilBI(t *testing.T) {
	client := tests.New(t)
	fake := httpclienttest.New(client).Respond("*", httpclienttest.Text("tidak boleh dipanggil"))

	client.GetJSON("/api/kurs/xyz").AssertNotFound()
	client.GetJSON("/api/kurs/idr").AssertNotFound()
	fake.AssertNothingSent()
}

func TestRiwayatKursMenolakTanggalTidakValid(t *testing.T) {
	client := tests.New(t)
	buatKursTransaksi(t, client, "USD", "2026-12-14", "18330.88", 1)

	client.GetJSON("/api/kurs/usd?dari=bukan-tanggal").AssertBadRequest().AssertJSONPathWhere("errors.dari", func(p []string) bool { return len(p) > 0 })
	client.GetJSON("/api/kurs/usd?sampai=2026-13-40").AssertBadRequest().AssertJSONPathWhere("errors.sampai", func(p []string) bool { return len(p) > 0 })
	client.GetJSON("/api/kurs/usd?dari=2026-12-10&sampai=2026-12-01").AssertBadRequest().AssertJSONPathWhere("errors.sampai", func(p []string) bool { return len(p) > 0 })
}

func TestRiwayatKursHalamanTidakValid(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/kurs/usd?page=0").AssertOK()
	client.GetJSON("/api/kurs/usd?page=abc").AssertOK()
	client.GetJSON("/api/jisdor?page=0").AssertOK()
	client.GetJSON("/api/jisdor?page=abc").AssertOK()
}

func TestKursTerbaruUsangSaatSinkronBerhasilTerakhirTerlaluLama(t *testing.T) {
	client := tests.New(t)
	sekarang := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	client.TravelTo(sekarang)
	buatKursTransaksi(t, client, "USD", "2026-12-14", "18330.88", 1)

	if err := cache.Put(client.Context(), "kurs:sinkron:berhasil", sekarang.Add(-6*24*time.Hour), 30*24*time.Hour); err != nil {
		t.Fatal(err)
	}

	client.GetJSON("/api/kurs").AssertOK().AssertJSONPath("usang", true)
}

func TestKursTerbaruTidakUsangSaatSinkronBaruWalauDataLamaKarenaLibur(t *testing.T) {
	client := tests.New(t)
	sekarang := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	client.TravelTo(sekarang)
	buatKursTransaksi(t, client, "USD", "2026-12-02", "18330.88", 1)

	if err := cache.Put(client.Context(), "kurs:sinkron:berhasil", sekarang.Add(-time.Hour), 30*24*time.Hour); err != nil {
		t.Fatal(err)
	}

	client.GetJSON("/api/kurs").AssertOK().AssertJSONPath("usang", false)
}

func TestKursTerbaruUsangSaatTanggalTerbaruLebihDariDuaMingguMeskipSinkronBaru(t *testing.T) {
	client := tests.New(t)
	sekarang := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	client.TravelTo(sekarang)
	buatKursTransaksi(t, client, "USD", "2026-11-20", "18330.88", 1)

	if err := cache.Put(client.Context(), "kurs:sinkron:berhasil", sekarang.Add(-time.Hour), 30*24*time.Hour); err != nil {
		t.Fatal(err)
	}

	client.GetJSON("/api/kurs").AssertOK().AssertJSONPath("usang", true)
}

func TestKursTerbaruUsangSaatTanpaCatatanSinkronDanDataDiambilEnamHariLalu(t *testing.T) {
	client := tests.New(t)
	sekarang := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	client.TravelTo(sekarang)

	_, err := factories.KursTransaksi.Create(client.Context(), func(k *models.KursTransaksi) {
		k.Tanggal = tanggal(t, "2026-12-14")
		k.DiambilPada = sekarang.Add(-6 * 24 * time.Hour)
	})
	if err != nil {
		t.Fatal(err)
	}

	client.GetJSON("/api/kurs").AssertOK().AssertJSONPath("usang", true)
}
