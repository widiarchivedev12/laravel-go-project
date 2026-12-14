package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/httpclienttest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGempaTerbaruMengembalikanFormatSendiri(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("data.bmkg.go.id/*", httpclienttest.Text(fixture(t, "bmkg/autogempa.json")))

	client.GetJSON("/api/gempa/terbaru").
		AssertOK().
		AssertJSONPath("sumber.nama", "BMKG").
		AssertJSONPath("usang", false).
		AssertJSONPath("data.magnitudo", 5.4).
		AssertJSONPath("data.lokasi", "111 km Tenggara MELONGUANE-SULUT").
		AssertJSONMissingPath("data.id")
}

func TestGempaTerbaruDicachePerMenit(t *testing.T) {
	client := tests.New(t)
	fake := httpclienttest.New(client).Respond("data.bmkg.go.id/*", httpclienttest.Text(fixture(t, "bmkg/autogempa.json")))

	client.GetJSON("/api/gempa/terbaru").AssertOK()
	client.GetJSON("/api/gempa/terbaru").AssertOK()
	fake.AssertSentCount(1)

	client.Travel(2 * time.Minute)
	client.GetJSON("/api/gempa/terbaru").AssertOK()
	fake.AssertSentCount(2)
}

func TestGempaTerbaruMenyajikanSnapshotUsangSaatBMKGDown(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("data.bmkg.go.id/*", httpclienttest.FailedConnection())

	_, err := factories.Gempa.Create(client.Context(), func(g *models.Gempa) {
		g.Magnitudo = 6.1
		g.Lokasi = "Snapshot lama"
	})
	if err != nil {
		t.Fatal(err)
	}

	client.GetJSON("/api/gempa/terbaru").
		AssertOK().
		AssertJSONPath("usang", true).
		AssertJSONPath("data.lokasi", "Snapshot lama").
		AssertJSONPath("sumber.nama", "BMKG")
}

func TestGempaTerbaruMengembalikan503TanpaSnapshot(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("data.bmkg.go.id/*", httpclienttest.Status(503))

	client.GetJSON("/api/gempa/terbaru").AssertServiceUnavailable()
}

func TestGempaTerbaruMenganggapHTMLSebagaiGagal(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("data.bmkg.go.id/*", httpclienttest.Text("<html>maintenance</html>"))

	_, err := factories.Gempa.Create(client.Context(), func(g *models.Gempa) { g.Lokasi = "Snapshot lama" })
	if err != nil {
		t.Fatal(err)
	}

	client.GetJSON("/api/gempa/terbaru").AssertOK().AssertJSONPath("usang", true)
}

func TestRiwayatGempaBerpaginasiDariYangTerbaru(t *testing.T) {
	client := tests.New(t)
	awal := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	for i := range 20 {
		_, err := factories.Gempa.Create(client.Context(), func(g *models.Gempa) {
			g.TerjadiPada = awal.Add(time.Duration(i) * time.Hour)
			g.Lokasi = fmt.Sprintf("Gempa %02d", i)
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	client.GetJSON("/api/gempa").
		AssertOK().
		AssertJSONPath("sumber.nama", "BMKG").
		AssertJSONCount("data.data", 15).
		AssertJSONPath("data.data.0.lokasi", "Gempa 19")

	client.GetJSON("/api/gempa?page=2").
		AssertOK().
		AssertJSONCount("data.data", 5).
		AssertJSONPath("data.data.4.lokasi", "Gempa 00")
}

func TestRiwayatGempaMenerimaHalamanTidakValid(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/gempa?page=0").AssertOK()
	client.GetJSON("/api/gempa?page=abc").AssertOK()
}

func TestGempaTerbaruGagalTidakDipukuliTerusKeBMKG(t *testing.T) {
	client := tests.New(t)
	fake := httpclienttest.New(client).Respond("data.bmkg.go.id/*", httpclienttest.FailedConnection())

	client.GetJSON("/api/gempa/terbaru").AssertServiceUnavailable()
	terkirim := len(fake.Sent())

	client.GetJSON("/api/gempa/terbaru").AssertServiceUnavailable()
	if len(fake.Sent()) != terkirim {
		t.Fatalf("permintaan kedua langsung memanggil BMKG lagi: %d -> %d", terkirim, len(fake.Sent()))
	}

	client.Travel(time.Minute)
	client.GetJSON("/api/gempa/terbaru").AssertServiceUnavailable()
	if len(fake.Sent()) <= terkirim {
		t.Fatal("setelah jeda, BMKG harus dicoba lagi")
	}
}
