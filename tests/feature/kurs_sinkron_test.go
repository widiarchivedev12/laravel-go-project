package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

type jawabanBI func(req *httpclienttest.Request) httpclienttest.Answer

func pasangBI(t *testing.T, client *laraveltest.Client, jawab jawabanBI) *httpclienttest.Fake {
	t.Helper()

	return httpclienttest.New(client).
		Respond("www.bi.go.id/*", httpclienttest.AnswerFunc(jawab)).
		PreventStrayRequests()
}

func jawabanNormal(t *testing.T) jawabanBI {
	t.Helper()

	jisdor := fixture(t, "bi/jisdor-usd.xml")
	kursUSD := fixture(t, "bi/kurs-usd.xml")
	kosong := fixture(t, "bi/kosong.xml")

	return func(req *httpclienttest.Request) httpclienttest.Answer {
		switch {
		case strings.HasSuffix(req.URL, "/getSubKursJisdor3"):
			return httpclienttest.Text(jisdor)
		case req.Data()["mts"] == "USD":
			return httpclienttest.Text(kursUSD)
		default:
			return httpclienttest.Text(kosong)
		}
	}
}

func tanggal(t *testing.T, teks string) date.Date {
	t.Helper()

	d, err := date.Parse(teks)
	if err != nil {
		t.Fatal(err)
	}

	return d
}

func TestSinkronkanKursMenyimpanJisdorDanKursTransaksi(t *testing.T) {
	client := tests.New(t)
	fake := pasangBI(t, client, jawabanNormal(t))

	if err := actions.SinkronkanKurs(client.Context(), tanggal(t, "2026-12-08"), tanggal(t, "2026-12-14")); err != nil {
		t.Fatal(err)
	}

	fake.AssertSentCount(17)
	client.AssertDatabaseCount("jisdor", 5)
	client.AssertDatabaseCount("kurs_transaksi", 5)
	client.AssertDatabaseHas("jisdor", db.Values{"tanggal": "2026-12-14", "nilai": "18421.00"})
	client.AssertDatabaseHas("kurs_transaksi", db.Values{"mata_uang": "USD", "tanggal": "2026-12-14", "beli": "18330.88", "jual": "18515.12"})
}

func TestSinkronkanKursIdempoten(t *testing.T) {
	client := tests.New(t)
	pasangBI(t, client, jawabanNormal(t))

	for range 2 {
		if err := actions.SinkronkanKurs(client.Context(), tanggal(t, "2026-12-08"), tanggal(t, "2026-12-14")); err != nil {
			t.Fatal(err)
		}
	}

	client.AssertDatabaseCount("jisdor", 5)
	client.AssertDatabaseCount("kurs_transaksi", 5)
}

func TestSinkronkanKursMemperbaruiNilaiYangBerubah(t *testing.T) {
	client := tests.New(t)
	normal := jawabanNormal(t)
	direvisi := false

	pasangBI(t, client, func(req *httpclienttest.Request) httpclienttest.Answer {
		jawab := normal(req)
		if !direvisi || req.Data()["mts"] != "USD" || strings.HasSuffix(req.URL, "/getSubKursJisdor3") {
			return jawab
		}

		return httpclienttest.Text(strings.Replace(fixture(t, "bi/kurs-usd.xml"), "18330.88", "18999.99", 1))
	})

	dari, sampai := tanggal(t, "2026-12-08"), tanggal(t, "2026-12-14")
	if err := actions.SinkronkanKurs(client.Context(), dari, sampai); err != nil {
		t.Fatal(err)
	}

	direvisi = true
	if err := actions.SinkronkanKurs(client.Context(), dari, sampai); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("kurs_transaksi", 5)
	client.AssertDatabaseHas("kurs_transaksi", db.Values{"mata_uang": "USD", "tanggal": "2026-12-14", "beli": "18999.99"})
}

func TestSinkronkanKursMenyimpanNominalJPYApaAdanya(t *testing.T) {
	client := tests.New(t)
	normal := jawabanNormal(t)

	pasangBI(t, client, func(req *httpclienttest.Request) httpclienttest.Answer {
		if req.Data()["mts"] != "JPY" {
			return normal(req)
		}

		jpy := strings.NewReplacer(
			"USD  ", "JPY  ",
			"<nil_subkurslokal>1.00<", "<nil_subkurslokal>100.00<",
			"18330.88", "11367.99",
		).Replace(fixture(t, "bi/kurs-usd.xml"))

		return httpclienttest.Text(jpy)
	})

	if err := actions.SinkronkanKurs(client.Context(), tanggal(t, "2026-12-08"), tanggal(t, "2026-12-14")); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("kurs_transaksi", db.Values{"mata_uang": "JPY", "tanggal": "2026-12-14", "nominal": 100, "beli": "11367.99"})
	client.AssertDatabaseHas("kurs_transaksi", db.Values{"mata_uang": "USD", "tanggal": "2026-12-14", "nominal": 1})
}

func TestSinkronkanKursDataSetKosongTidakMenghapusDataLama(t *testing.T) {
	client := tests.New(t)
	kosong := fixture(t, "bi/kosong.xml")
	pasangBI(t, client, func(*httpclienttest.Request) httpclienttest.Answer { return httpclienttest.Text(kosong) })

	if _, err := factories.KursTransaksi.Create(client.Context(), func(k *models.KursTransaksi) { k.MataUang = "EUR" }); err != nil {
		t.Fatal(err)
	}

	if err := actions.SinkronkanKurs(client.Context(), tanggal(t, "2026-12-13"), tanggal(t, "2026-12-14")); err != nil {
		t.Fatalf("akhir pekan tanpa data bukan kegagalan: %v", err)
	}

	client.AssertDatabaseCount("kurs_transaksi", 1)
}

func TestSinkronkanKursLanjutKeMataUangLainSaatSatuGagal(t *testing.T) {
	client := tests.New(t)
	normal := jawabanNormal(t)

	pasangBI(t, client, func(req *httpclienttest.Request) httpclienttest.Answer {
		if req.Data()["mts"] == "EUR" {
			return httpclienttest.FailedConnection()
		}

		return normal(req)
	})

	err := actions.SinkronkanKurs(client.Context(), tanggal(t, "2026-12-08"), tanggal(t, "2026-12-14"))
	if err == nil || !strings.Contains(err.Error(), "EUR") {
		t.Fatalf("err = %v, want galat yang menyebut EUR", err)
	}

	client.AssertDatabaseCount("kurs_transaksi", 5)
}

func TestSinkronkanKursTerjadwalMenandaiGagalDanMenghapusSaatPulih(t *testing.T) {
	client := tests.New(t)
	normal := jawabanNormal(t)
	diblokir := fixture(t, "bi/diblokir.html")
	blokir := true

	pasangBI(t, client, func(req *httpclienttest.Request) httpclienttest.Answer {
		if blokir {
			return httpclienttest.Text(diblokir)
		}

		return normal(req)
	})

	if err := actions.SinkronkanKursTerjadwal(client.Context()); err == nil {
		t.Fatal("halaman blokir harus dianggap gagal")
	}

	if ada, _ := cache.Has(client.Context(), "kurs:sinkron:gagal"); !ada {
		t.Fatal("penanda gagal harus menyala setelah sinkron gagal")
	}

	blokir = false
	if err := actions.SinkronkanKursTerjadwal(client.Context()); err != nil {
		t.Fatal(err)
	}

	if ada, _ := cache.Has(client.Context(), "kurs:sinkron:gagal"); ada {
		t.Fatal("penanda gagal harus hilang setelah sinkron berhasil")
	}
}

func TestSinkronkanKursTerjadwalMengambilTujuhHariTerakhir(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC))
	fake := pasangBI(t, client, jawabanNormal(t))

	if err := actions.SinkronkanKursTerjadwal(client.Context()); err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasSuffix(req.URL, "/getSubKursJisdor3") &&
			req.Data()["startDate"] == "2026-12-07" && req.Data()["endDate"] == "2026-12-14"
	})
}

func TestKursImporMemakaiOpsiHari(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC))
	fake := pasangBI(t, client, jawabanNormal(t))

	client.Command("kurs:impor --hari=30").
		AssertSuccessful().
		AssertErrorOutputContains("5 JISDOR").
		AssertErrorOutputContains("5 kurs transaksi")

	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasSuffix(req.URL, "/getSubKursJisdor3") && req.Data()["startDate"] == "2026-11-14"
	})
}

func TestKursImporGagalSaatBIDiblokir(t *testing.T) {
	client := tests.New(t)
	diblokir := fixture(t, "bi/diblokir.html")
	pasangBI(t, client, func(*httpclienttest.Request) httpclienttest.Answer { return httpclienttest.Text(diblokir) })

	client.Command("kurs:impor --hari=30").AssertFailed()
}

func TestPantauKursDijadwalkanHariKerja(t *testing.T) {
	client := tests.New(t)

	client.Command("schedule:list").AssertSuccessful().AssertOutputContains("pantau-kurs")
}

func TestSinkronkanKursGagalJisdorSajaTidakMenandaiKursUsang(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC))
	normal := jawabanNormal(t)

	pasangBI(t, client, func(req *httpclienttest.Request) httpclienttest.Answer {
		if strings.HasSuffix(req.URL, "/getSubKursJisdor3") {
			return httpclienttest.FailedConnection()
		}

		return normal(req)
	})

	if err := actions.SinkronkanKursTerjadwal(client.Context()); err == nil {
		t.Fatal("kegagalan JISDOR harus tetap dilaporkan sebagai galat")
	}

	client.GetJSON("/api/kurs").AssertOK().AssertJSONPath("usang", false)
}

func TestSinkronkanKursGagalKursTransaksiMenandaiUsang(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC))
	normal := jawabanNormal(t)

	pasangBI(t, client, func(req *httpclienttest.Request) httpclienttest.Answer {
		if req.Data()["mts"] == "EUR" {
			return httpclienttest.FailedConnection()
		}

		return normal(req)
	})

	if err := actions.SinkronkanKursTerjadwal(client.Context()); err == nil {
		t.Fatal("harus gagal saat satu mata uang gagal")
	}

	client.GetJSON("/api/kurs").AssertOK().AssertJSONPath("usang", true)
}

func TestKursImporBerhasilMenghapusPenandaGagal(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC))
	pasangBI(t, client, jawabanNormal(t))

	if err := cache.Put(client.Context(), "kurs:sinkron:gagal", true, time.Hour); err != nil {
		t.Fatal(err)
	}

	client.Command("kurs:impor --hari=30").AssertSuccessful()

	if ada, _ := cache.Has(client.Context(), "kurs:sinkron:gagal"); ada {
		t.Fatal("impor yang berhasil harus menghapus penanda gagal")
	}

	client.GetJSON("/api/kurs").AssertOK().AssertJSONPath("usang", false)
}
