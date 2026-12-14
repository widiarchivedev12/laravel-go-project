package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/commands"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func buatSnapshotCuaca(t *testing.T, client *laraveltest.Client, kode string, umur time.Duration) {
	t.Helper()

	snapshot := models.SnapshotCuaca{
		KodeWilayah: kode,
		Data:        db.JSON[models.PrakiraanCuaca]{},
		DiambilPada: date.Now(client.Context()).Add(-umur),
	}
	if err := model.Create(client.Context(), &snapshot); err != nil {
		t.Fatal(err)
	}
}

func TestPangkasSnapshotCuacaMenghapusYangLebihTuaDari30Hari(t *testing.T) {
	client := tests.New(t)
	hari := 24 * time.Hour

	buatSnapshotCuaca(t, client, "lama", 31*hari)
	buatSnapshotCuaca(t, client, "hampir", 29*hari)
	buatSnapshotCuaca(t, client, "baru", hari)

	if err := commands.PangkasSnapshotCuaca(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseMissing("snapshot_cuaca", db.Values{"kode_wilayah": "lama"})
	client.AssertDatabaseHas("snapshot_cuaca", db.Values{"kode_wilayah": "hampir"})
	client.AssertDatabaseHas("snapshot_cuaca", db.Values{"kode_wilayah": "baru"})
}

func TestPangkasSnapshotCuacaTidakMenyentuhGempa(t *testing.T) {
	client := tests.New(t)

	_, err := factories.Gempa.Create(client.Context(), func(g *models.Gempa) {
		g.TerjadiPada = date.Now(client.Context()).AddDate(-1, 0, 0)
		g.DiambilPada = g.TerjadiPada
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := commands.PangkasSnapshotCuaca(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("gempa", 1)
}

func TestPangkasSnapshotCuacaDijadwalkanHarian(t *testing.T) {
	client := tests.New(t)

	client.Command("schedule:list").AssertSuccessful().AssertOutputContains("pangkas-snapshot-cuaca")
}
