package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/tests"
)

func imporWilayah(t *testing.T, client *laraveltest.Client) {
	t.Helper()

	client.Command("wilayah:import ../testdata/wilayah.csv").AssertSuccessful()
}

func TestImporWilayahMengisiKelurahanSaja(t *testing.T) {
	client := tests.New(t)

	imporWilayah(t, client)

	client.AssertDatabaseCount("wilayah", 5)
	client.AssertDatabaseHas("wilayah", db.Values{
		"kode":      "31.71.03.1001",
		"nama":      "Kemayoran",
		"kecamatan": "Kemayoran",
		"kota":      "Kota Administrasi Jakarta Pusat",
		"provinsi":  "DKI Jakarta",
	})
}

func TestImporWilayahDuaKaliTidakMenggandakan(t *testing.T) {
	client := tests.New(t)

	imporWilayah(t, client)
	imporWilayah(t, client)

	client.AssertDatabaseCount("wilayah", 5)
}

func TestImporWilayahMenolakFileTidakAda(t *testing.T) {
	client := tests.New(t)

	client.Command("wilayah:import ../testdata/tidak-ada.csv").AssertFailed()
}

func TestCariWilayahMenurutNamaKelurahan(t *testing.T) {
	client := tests.New(t)
	imporWilayah(t, client)

	client.GetJSON("/api/wilayah?q=gegerkalong").
		AssertOK().
		AssertJSONCount("data.data", 1).
		AssertJSONPath("data.data.0.kode", "32.73.01.1001").
		AssertJSONPath("data.data.0.nama", "Gegerkalong").
		AssertJSONPath("data.data.0.kecamatan", "Sukasari").
		AssertJSONPath("data.data.0.kota", "Kota Bandung").
		AssertJSONPath("data.data.0.provinsi", "Jawa Barat").
		AssertJSONMissingPath("data.data.0.id")
}

func TestCariWilayahMenurutKecamatan(t *testing.T) {
	client := tests.New(t)
	imporWilayah(t, client)

	client.GetJSON("/api/wilayah?q=sukasari").AssertOK().AssertJSONCount("data.data", 2)
}

func TestCariWilayahMenurutKotaTanpaMembedakanHuruf(t *testing.T) {
	client := tests.New(t)
	imporWilayah(t, client)

	client.GetJSON("/api/wilayah?q=KOTA%20BANDUNG").
		AssertOK().
		AssertJSONCount("data.data", 2).
		AssertJSONPath("data.data.0.nama", "Gegerkalong").
		AssertJSONPath("data.data.1.nama", "Isola")
}

func TestCariWilayahUrutNamaLaluKode(t *testing.T) {
	client := tests.New(t)
	imporWilayah(t, client)

	client.GetJSON("/api/wilayah?q=kemayoran").
		AssertOK().
		AssertJSONCount("data.data", 3).
		AssertJSONPath("data.data.0.kode", "31.71.03.1002").
		AssertJSONPath("data.data.1.kode", "31.71.03.1001").
		AssertJSONPath("data.data.2.kode", "32.01.01.2001")
}

func TestCariWilayahMewajibkanTigaKarakter(t *testing.T) {
	client := tests.New(t)
	imporWilayah(t, client)

	client.GetJSON("/api/wilayah?q=ab").AssertBadRequest()
	client.GetJSON("/api/wilayah").AssertBadRequest()
}

func TestCariWilayahMenganggapWildcardSebagaiTeksBiasa(t *testing.T) {
	client := tests.New(t)
	imporWilayah(t, client)

	client.GetJSON("/api/wilayah?q=%25%25%25").AssertOK().AssertJSONCount("data.data", 0)
	client.GetJSON("/api/wilayah?q=___").AssertOK().AssertJSONCount("data.data", 0)
}

func TestCariWilayahMenerimaHalamanTidakValid(t *testing.T) {
	client := tests.New(t)
	imporWilayah(t, client)

	client.GetJSON("/api/wilayah?q=kemayoran&page=0").AssertOK()
	client.GetJSON("/api/wilayah?q=kemayoran&page=abc").AssertOK()
}
