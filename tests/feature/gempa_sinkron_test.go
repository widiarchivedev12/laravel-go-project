package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"

	"app/actions"
	"app/commands"
	"app/tests"
)

func TestSinkronkanGempaMenyimpanGempaBaru(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("data.bmkg.go.id/*", httpclienttest.Text(fixture(t, "bmkg/autogempa.json")))

	gempa, err := actions.SinkronkanGempa(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if gempa.ID == 0 || gempa.Magnitudo != 5.4 {
		t.Fatalf("gempa tersimpan salah: %+v", gempa)
	}

	client.AssertDatabaseCount("gempa", 1)
	client.AssertDatabaseHas("gempa", db.Values{"lokasi": "111 km Tenggara MELONGUANE-SULUT"})
}

func TestSinkronkanGempaDuaKaliTetapSatuBaris(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("data.bmkg.go.id/*", httpclienttest.Text(fixture(t, "bmkg/autogempa.json")))

	pertama, err := actions.SinkronkanGempa(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	kedua, err := actions.SinkronkanGempa(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if pertama.ID != kedua.ID {
		t.Fatalf("ID berbeda: %d vs %d", pertama.ID, kedua.ID)
	}

	client.AssertDatabaseCount("gempa", 1)
}

func TestSinkronkanGempaMenyimpanGempaBeruntun(t *testing.T) {
	client := tests.New(t)
	feed := fixture(t, "bmkg/autogempa.json")
	fake := httpclienttest.New(client).Respond("data.bmkg.go.id/*", httpclienttest.NewSequence(
		httpclienttest.Text(feed),
		httpclienttest.Text(strings.Replace(feed, "2026-12-12T11:20:37+00:00", "2026-12-12T12:00:00+00:00", 1)),
	))

	for range 2 {
		if _, err := actions.SinkronkanGempa(client.Context()); err != nil {
			t.Fatal(err)
		}
	}

	fake.AssertSentCount(2)
	client.AssertDatabaseCount("gempa", 2)
}

func TestSinkronkanGempaGagalTidakMenyentuhDatabase(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("data.bmkg.go.id/*", httpclienttest.FailedConnection())

	if _, err := actions.SinkronkanGempa(client.Context()); err == nil {
		t.Fatal("harus gagal saat BMKG tidak terjangkau")
	}

	client.AssertDatabaseCount("gempa", 0)
}

func TestPantauGempaMenyimpanGempa(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("data.bmkg.go.id/*", httpclienttest.Text(fixture(t, "bmkg/autogempa.json")))

	if err := commands.PantauGempa(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("gempa", 1)
}

func TestPantauGempaDijadwalkan(t *testing.T) {
	client := tests.New(t)

	client.Command("schedule:list").AssertSuccessful().AssertOutputContains("pantau-gempa")
}

func TestSinkronkanGempaMemperbaruiGempaYangDirevisiBMKG(t *testing.T) {
	client := tests.New(t)
	feed := fixture(t, "bmkg/autogempa.json")
	revisi := strings.Replace(feed, `"Magnitude":"5.4"`, `"Magnitude":"5.6"`, 1)
	revisi = strings.Replace(revisi, `"Coordinates":"3.00,126.81"`, `"Coordinates":"3.05,126.90"`, 1)
	httpclienttest.New(client).Respond("data.bmkg.go.id/*", httpclienttest.NewSequence(
		httpclienttest.Text(feed),
		httpclienttest.Text(revisi),
	))

	for range 2 {
		if _, err := actions.SinkronkanGempa(client.Context()); err != nil {
			t.Fatal(err)
		}
	}

	client.AssertDatabaseCount("gempa", 1)
	client.AssertDatabaseHas("gempa", db.Values{"magnitudo": 5.6, "lintang": 3.05, "bujur": 126.90})
}
