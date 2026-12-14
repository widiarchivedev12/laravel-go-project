package feature_test

import (
	"errors"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/bi"
	"app/services"
	"app/tests"
)

func rentangDesember(t *testing.T) (date.Date, date.Date) {
	t.Helper()

	dari, err := date.Parse("2026-12-08")
	if err != nil {
		t.Fatal(err)
	}

	sampai, err := date.Parse("2026-12-14")
	if err != nil {
		t.Fatal(err)
	}

	return dari, sampai
}

func fakeBIDenganIsi(t *testing.T, client *laraveltest.Client, isi string) *httpclienttest.Fake {
	t.Helper()

	return httpclienttest.New(client).
		Respond("www.bi.go.id/*", httpclienttest.Text(isi).WithHeader("Content-Type", "text/xml")).
		PreventStrayRequests()
}

func TestKlienBIMemetakanJisdor(t *testing.T) {
	client := tests.New(t)
	fakeBIDenganIsi(t, client, fixture(t, "bi/jisdor-usd.xml"))
	dari, sampai := rentangDesember(t)

	hasil, err := services.From(client.Context()).BI.Jisdor(client.Context(), dari, sampai)
	if err != nil {
		t.Fatal(err)
	}

	if len(hasil) != 5 {
		t.Fatalf("jumlah baris = %d, want 5", len(hasil))
	}

	if hasil[0].Tanggal.String() != "2026-12-14" || hasil[0].Nilai.String() != "18421.00" {
		t.Fatalf("baris pertama salah: %+v", hasil[0])
	}
}

func TestKlienBIMemetakanKursTransaksi(t *testing.T) {
	client := tests.New(t)
	fakeBIDenganIsi(t, client, fixture(t, "bi/kurs-usd.xml"))
	dari, sampai := rentangDesember(t)

	hasil, err := services.From(client.Context()).BI.KursTransaksi(client.Context(), "USD", dari, sampai)
	if err != nil {
		t.Fatal(err)
	}

	if len(hasil) != 5 {
		t.Fatalf("jumlah baris = %d, want 5", len(hasil))
	}

	baris := hasil[0]
	if baris.MataUang != "USD" || baris.Nominal != 1 || baris.Tanggal.String() != "2026-12-14" ||
		baris.Beli.String() != "18330.88" || baris.Jual.String() != "18515.12" {
		t.Fatalf("baris pertama salah: %+v", baris)
	}
}

func TestKlienBIMengirimPOSTFormDenganUserAgent(t *testing.T) {
	client := tests.New(t)
	fake := fakeBIDenganIsi(t, client, fixture(t, "bi/jisdor-usd.xml"))
	dari, sampai := rentangDesember(t)
	biKlien := services.From(client.Context()).BI

	if _, err := biKlien.Jisdor(client.Context(), dari, sampai); err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == "POST" &&
			strings.HasSuffix(req.URL, "/wskursbi.asmx/getSubKursJisdor3") &&
			req.Data()["mts"] == "USD" &&
			req.Data()["startDate"] == "2026-12-08" &&
			req.Data()["endDate"] == "2026-12-14" &&
			req.HasHeader("User-Agent", "Mozilla/5.0 (compatible; api-publik/1.0)")
	})
}

func TestKlienBIKursTransaksiMemakaiNamaFieldHurufKecil(t *testing.T) {
	client := tests.New(t)
	fake := fakeBIDenganIsi(t, client, fixture(t, "bi/kurs-usd.xml"))
	dari, sampai := rentangDesember(t)

	if _, err := services.From(client.Context()).BI.KursTransaksi(client.Context(), "JPY", dari, sampai); err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasSuffix(req.URL, "/wskursbi.asmx/getSubKursLokal3") &&
			req.Data()["mts"] == "JPY" &&
			req.Data()["startdate"] == "2026-12-08" &&
			req.Data()["enddate"] == "2026-12-14"
	})
}

func TestKlienBIDataSetKosongBukanGalat(t *testing.T) {
	client := tests.New(t)
	fakeBIDenganIsi(t, client, fixture(t, "bi/kosong.xml"))
	dari, sampai := rentangDesember(t)
	biKlien := services.From(client.Context()).BI

	jisdor, err := biKlien.Jisdor(client.Context(), dari, sampai)
	if err != nil || len(jisdor) != 0 {
		t.Fatalf("Jisdor: len=%d err=%v, want kosong tanpa galat", len(jisdor), err)
	}

	kurs, err := biKlien.KursTransaksi(client.Context(), "USD", dari, sampai)
	if err != nil || len(kurs) != 0 {
		t.Fatalf("KursTransaksi: len=%d err=%v, want kosong tanpa galat", len(kurs), err)
	}
}

func TestKlienBIMenganggapHalamanBlokirSebagaiGagal(t *testing.T) {
	client := tests.New(t)
	fakeBIDenganIsi(t, client, fixture(t, "bi/diblokir.html"))
	dari, sampai := rentangDesember(t)
	biKlien := services.From(client.Context()).BI

	if _, err := biKlien.Jisdor(client.Context(), dari, sampai); !errors.Is(err, bi.ErrDiblokir) {
		t.Errorf("Jisdor err = %v, want bi.ErrDiblokir", err)
	}

	if _, err := biKlien.KursTransaksi(client.Context(), "USD", dari, sampai); !errors.Is(err, bi.ErrDiblokir) {
		t.Errorf("KursTransaksi err = %v, want bi.ErrDiblokir", err)
	}
}

func TestKlienBIMengembalikanGalatSaat429DanKoneksiGagal(t *testing.T) {
	client := tests.New(t)
	dari, sampai := rentangDesember(t)
	biKlien := services.From(client.Context()).BI

	httpclienttest.New(client).Respond("www.bi.go.id/*", httpclienttest.Status(429))

	if _, err := biKlien.Jisdor(client.Context(), dari, sampai); err == nil {
		t.Error("harus gagal saat 429")
	}

	client2 := tests.New(t)
	httpclienttest.New(client2).Respond("www.bi.go.id/*", httpclienttest.FailedConnection())

	if _, err := services.From(client2.Context()).BI.Jisdor(client2.Context(), dari, sampai); err == nil {
		t.Error("harus gagal saat koneksi putus")
	}
}

func TestKlienBIMenolakNilaiYangTidakBisaDiurai(t *testing.T) {
	client := tests.New(t)
	rusak := strings.Replace(fixture(t, "bi/kurs-usd.xml"), "<beli_subkurslokal>18330.88<", "<beli_subkurslokal>abc<", 1)
	fakeBIDenganIsi(t, client, rusak)
	dari, sampai := rentangDesember(t)

	_, err := services.From(client.Context()).BI.KursTransaksi(client.Context(), "USD", dari, sampai)
	if err == nil || !strings.Contains(err.Error(), "beli") {
		t.Fatalf("err = %v, want galat yang menyebut kolom beli", err)
	}
}
