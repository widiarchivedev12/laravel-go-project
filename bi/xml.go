package bi

import (
	"encoding/xml"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
)

type baris map[string]string

func (b *baris) UnmarshalXML(d *xml.Decoder, _ xml.StartElement) error {
	*b = baris{}

	for {
		token, err := d.Token()
		if err != nil {
			return err
		}

		switch t := token.(type) {
		case xml.StartElement:
			var isi string
			if err := d.DecodeElement(&isi, &t); err != nil {
				return err
			}

			(*b)[t.Name.Local] = strings.TrimSpace(isi)
		case xml.EndElement:
			return nil
		}
	}
}

type dataSet struct {
	Baris []baris `xml:"diffgram>NewDataSet>Table"`
}

func uraiDataSet(body string) ([]baris, error) {
	if !strings.Contains(body, "<DataSet") {
		return nil, ErrDiblokir
	}

	var ds dataSet
	if err := xml.Unmarshal([]byte(body), &ds); err != nil {
		return nil, fmt.Errorf("bi: XML tidak valid: %w", err)
	}

	return ds.Baris, nil
}

func petakanJisdor(semua []baris) ([]models.Jisdor, error) {
	hasil := make([]models.Jisdor, 0, len(semua))

	for _, b := range semua {
		tanggal, err := tanggalBaris(b, "tgl_subkursasing")
		if err != nil {
			return nil, err
		}

		nilai, err := desimalBaris(b, "beli_subkursasing")
		if err != nil {
			return nil, err
		}

		hasil = append(hasil, models.Jisdor{Tanggal: tanggal, Nilai: nilai})
	}

	return hasil, nil
}

func petakanKursTransaksi(semua []baris) ([]models.KursTransaksi, error) {
	hasil := make([]models.KursTransaksi, 0, len(semua))

	for _, b := range semua {
		tanggal, err := tanggalBaris(b, "tgl_subkurslokal")
		if err != nil {
			return nil, err
		}

		nominal, err := nominalBaris(b, "nil_subkurslokal")
		if err != nil {
			return nil, err
		}

		beli, err := desimalBaris(b, "beli_subkurslokal")
		if err != nil {
			return nil, err
		}

		jual, err := desimalBaris(b, "jual_subkurslokal")
		if err != nil {
			return nil, err
		}

		hasil = append(hasil, models.KursTransaksi{
			MataUang: strings.ToUpper(b["mts_subkurslokal"]),
			Tanggal:  tanggal,
			Nominal:  nominal,
			Beli:     beli,
			Jual:     jual,
		})
	}

	return hasil, nil
}

func tanggalBaris(b baris, kolom string) (date.Date, error) {
	teks := b[kolom]
	if len(teks) < 10 {
		return date.Date{}, fmt.Errorf("bi: kolom %s kosong atau tidak valid: %q", kolom, teks)
	}

	tanggal, err := date.Parse(teks[:10])
	if err != nil {
		return date.Date{}, fmt.Errorf("bi: kolom %s tidak valid: %w", kolom, err)
	}

	return tanggal, nil
}

func desimalBaris(b baris, kolom string) (numeric.Decimal, error) {
	nilai, err := numeric.Parse(b[kolom])
	if err != nil {
		return numeric.Decimal{}, fmt.Errorf("bi: kolom %s tidak valid: %w", kolom, err)
	}

	return nilai, nil
}

func nominalBaris(b baris, kolom string) (int64, error) {
	bulat, pecahan, _ := strings.Cut(b[kolom], ".")
	if strings.Trim(pecahan, "0") != "" {
		return 0, fmt.Errorf("bi: kolom %s bukan bilangan bulat: %q", kolom, b[kolom])
	}

	var nominal int64
	if _, err := fmt.Sscanf(bulat, "%d", &nominal); err != nil || nominal <= 0 {
		return 0, fmt.Errorf("bi: kolom %s tidak valid: %q", kolom, b[kolom])
	}

	return nominal, nil
}
