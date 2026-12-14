package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

func wilayahJakarta(t *testing.T, client *laraveltest.Client) {
	t.Helper()

	if _, err := factories.Wilayah.Create(client.Context()); err != nil {
		t.Fatal(err)
	}
}

func fixtureCuaca(t *testing.T) httpclienttest.Answer {
	t.Helper()

	return httpclienttest.Text(fixture(t, "bmkg/cuaca.json")).WithHeader("Content-Type", "application/json")
}

func TestCuacaMengembalikanPrakiraanDanMenyimpanSnapshot(t *testing.T) {
	client := tests.New(t)
	wilayahJakarta(t, client)
	httpclienttest.New(client).Respond("api.bmkg.go.id/*", fixtureCuaca(t))

	client.GetJSON("/api/cuaca/31.71.03.1001").
		AssertOK().
		AssertJSONPath("sumber.nama", "BMKG").
		AssertJSONPath("usang", false).
		AssertJSONPath("data.lokasi.kode", "31.71.03.1001").
		AssertJSONPath("data.lokasi.desa", "Kemayoran").
		AssertJSONPath("data.prakiraan.0.cuaca", "Berawan").
		AssertJSONPath("data.prakiraan.0.suhu_c", 28)

	client.AssertDatabaseCount("snapshot_cuaca", 1)
}

func TestCuacaDicacheSelama10Menit(t *testing.T) {
	client := tests.New(t)
	wilayahJakarta(t, client)
	fake := httpclienttest.New(client).Respond("api.bmkg.go.id/*", fixtureCuaca(t))

	client.GetJSON("/api/cuaca/31.71.03.1001").AssertOK()
	client.GetJSON("/api/cuaca/31.71.03.1001").AssertOK()
	fake.AssertSentCount(1)
	client.AssertDatabaseCount("snapshot_cuaca", 1)

	client.Travel(11 * time.Minute)
	client.GetJSON("/api/cuaca/31.71.03.1001").AssertOK()
	fake.AssertSentCount(2)
	client.AssertDatabaseCount("snapshot_cuaca", 2)
}

func TestCuacaMenyajikanSnapshotTerakhirSebagaiUsang(t *testing.T) {
	client := tests.New(t)
	wilayahJakarta(t, client)
	httpclienttest.New(client).Respond("api.bmkg.go.id/*", httpclienttest.NewSequence(
		fixtureCuaca(t),
	).WhenEmpty(httpclienttest.FailedConnection()))

	client.GetJSON("/api/cuaca/31.71.03.1001").AssertOK().AssertJSONPath("usang", false)

	client.Travel(11 * time.Minute)

	client.GetJSON("/api/cuaca/31.71.03.1001").
		AssertOK().
		AssertJSONPath("usang", true).
		AssertJSONPath("data.lokasi.kode", "31.71.03.1001").
		AssertJSONPath("sumber.nama", "BMKG")
}

func TestCuacaBMKGDownTanpaSnapshotMengembalikan503(t *testing.T) {
	client := tests.New(t)
	wilayahJakarta(t, client)
	httpclienttest.New(client).Respond("api.bmkg.go.id/*", httpclienttest.FailedConnection())

	client.GetJSON("/api/cuaca/31.71.03.1001").AssertServiceUnavailable()
}

func TestCuacaMenyajikanSnapshotSaatBMKGMembatas429(t *testing.T) {
	client := tests.New(t)
	wilayahJakarta(t, client)
	fake := httpclienttest.New(client).Respond("api.bmkg.go.id/*", httpclienttest.NewSequence(
		fixtureCuaca(t),
	).WhenEmpty(httpclienttest.Status(429)))

	client.GetJSON("/api/cuaca/31.71.03.1001").AssertOK()
	client.Travel(11 * time.Minute)

	client.GetJSON("/api/cuaca/31.71.03.1001").AssertOK().AssertJSONPath("usang", true)

	if n := len(fake.Sent()); n > 4 {
		t.Fatalf("permintaan ke BMKG = %d, retry harus dibatasi", n)
	}
}

func TestCuacaKodeTidakDikenalMengembalikan404TanpaMemanggilBMKG(t *testing.T) {
	client := tests.New(t)
	wilayahJakarta(t, client)
	fake := httpclienttest.New(client).Respond("*", fixtureCuaca(t))

	client.GetJSON("/api/cuaca/99.99.99.9999").AssertNotFound()
	client.GetJSON("/api/cuaca/..%2Fx").AssertNotFound()
	fake.AssertNothingSent()
}

func TestCuacaMenganggapHTMLSebagaiGagal(t *testing.T) {
	client := tests.New(t)
	wilayahJakarta(t, client)
	httpclienttest.New(client).Respond("api.bmkg.go.id/*", httpclienttest.NewSequence(
		fixtureCuaca(t),
	).WhenEmpty(httpclienttest.Text("<html>maintenance</html>")))

	client.GetJSON("/api/cuaca/31.71.03.1001").AssertOK()
	client.Travel(11 * time.Minute)

	client.GetJSON("/api/cuaca/31.71.03.1001").AssertOK().AssertJSONPath("usang", true)
}

func TestCuacaGagalTidakDipukuliTerusKeBMKG(t *testing.T) {
	client := tests.New(t)
	wilayahJakarta(t, client)
	fake := httpclienttest.New(client).Respond("api.bmkg.go.id/*", httpclienttest.FailedConnection())

	client.GetJSON("/api/cuaca/31.71.03.1001").AssertServiceUnavailable()
	terkirim := len(fake.Sent())

	client.GetJSON("/api/cuaca/31.71.03.1001").AssertServiceUnavailable()
	if len(fake.Sent()) != terkirim {
		t.Fatalf("permintaan kedua langsung memanggil BMKG lagi: %d -> %d", terkirim, len(fake.Sent()))
	}

	client.Travel(time.Minute)
	client.GetJSON("/api/cuaca/31.71.03.1001").AssertServiceUnavailable()
	if len(fake.Sent()) <= terkirim {
		t.Fatal("setelah jeda, BMKG harus dicoba lagi")
	}
}
