package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/httpclienttest"

	"app/services"
	"app/tests"
)

func TestKlienBMKGMemetakanGempaTerbaru(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).
		Respond("data.bmkg.go.id/*", httpclienttest.Text(fixture(t, "bmkg/autogempa.json")).WithHeader("Content-Type", "application/json")).
		PreventStrayRequests()

	gempa, err := services.From(client.Context()).BMKG.GempaTerbaru(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if gempa.Magnitudo != 5.4 || gempa.Lintang != 3.00 || gempa.Bujur != 126.81 || gempa.KedalamanKm != 10 {
		t.Fatalf("angka gempa salah: %+v", gempa)
	}

	if want := time.Date(2026, 12, 12, 11, 20, 37, 0, time.UTC); !gempa.TerjadiPada.Equal(want) {
		t.Fatalf("TerjadiPada = %s, want %s", gempa.TerjadiPada, want)
	}

	if gempa.Lokasi != "111 km Tenggara MELONGUANE-SULUT" || gempa.Potensi != "Tidak berpotensi tsunami" {
		t.Fatalf("teks gempa salah: %+v", gempa)
	}

	if gempa.Dirasakan != nil {
		t.Fatalf("Dirasakan = %q, want nil untuk string kosong", *gempa.Dirasakan)
	}
}

func TestKlienBMKGMemetakanCuaca(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).
		Respond("api.bmkg.go.id/*", httpclienttest.Text(fixture(t, "bmkg/cuaca.json")).WithHeader("Content-Type", "application/json")).
		PreventStrayRequests()

	cuaca, err := services.From(client.Context()).BMKG.Cuaca(client.Context(), "31.71.03.1001")
	if err != nil {
		t.Fatal(err)
	}

	lokasi := cuaca.Lokasi
	if lokasi.Kode != "31.71.03.1001" || lokasi.Desa != "Kemayoran" || lokasi.Kecamatan != "Kemayoran" ||
		lokasi.Kota != "Kota Adm. Jakarta Pusat" || lokasi.Provinsi != "DKI Jakarta" {
		t.Fatalf("lokasi salah: %+v", lokasi)
	}

	if len(cuaca.Prakiraan) < 2 {
		t.Fatalf("prakiraan harus diratakan dari semua hari, dapat %d", len(cuaca.Prakiraan))
	}

	pertama := cuaca.Prakiraan[0]
	if want := time.Date(2026, 12, 14, 14, 0, 0, 0, time.UTC); !pertama.Waktu.Equal(want) {
		t.Fatalf("Waktu = %s, want %s", pertama.Waktu, want)
	}

	if pertama.SuhuC != 28 || pertama.KelembapanPersen != 88 || pertama.Cuaca != "Berawan" ||
		pertama.KecepatanAnginKmj != 2.4 || pertama.ArahAngin != "E" || pertama.TutupanAwanPersen != 99 {
		t.Fatalf("prakiraan pertama salah: %+v", pertama)
	}
}

func TestKlienBMKGMenolakRespons200YangBukanJSON(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("*", httpclienttest.Text("<html>maintenance</html>"))
	bmkg := services.From(client.Context()).BMKG

	if _, err := bmkg.GempaTerbaru(client.Context()); err == nil {
		t.Error("GempaTerbaru harus gagal untuk HTML")
	}

	if _, err := bmkg.Cuaca(client.Context(), "31.71.03.1001"); err == nil {
		t.Error("Cuaca harus gagal untuk HTML")
	}
}

func TestKlienBMKGMenolakJSONTanpaFieldWajib(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("*", httpclienttest.JSON(map[string]any{"Infogempa": map[string]any{}}))

	if _, err := services.From(client.Context()).BMKG.GempaTerbaru(client.Context()); err == nil {
		t.Error("GempaTerbaru harus gagal untuk JSON tanpa gempa")
	}
}

func TestKlienBMKGMengembalikanErrorSaat429(t *testing.T) {
	client := tests.New(t)
	fake := httpclienttest.New(client).Respond("*", httpclienttest.Status(429))

	if _, err := services.From(client.Context()).BMKG.Cuaca(client.Context(), "31.71.03.1001"); err == nil {
		t.Fatal("harus gagal saat 429")
	}

	if n := len(fake.Sent()); n < 1 || n > 3 {
		t.Fatalf("permintaan terkirim = %d, want 1..3", n)
	}
}
