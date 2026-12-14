package bmkg

import (
	"errors"
	"fmt"
	"time"

	"app/models"
)

type cuacaPayload struct {
	Lokasi struct {
		Adm4      string `json:"adm4"`
		Provinsi  string `json:"provinsi"`
		Kotkab    string `json:"kotkab"`
		Kecamatan string `json:"kecamatan"`
		Desa      string `json:"desa"`
	} `json:"lokasi"`
	Data []struct {
		Cuaca [][]cuacaItem `json:"cuaca"`
	} `json:"data"`
}

type cuacaItem struct {
	Datetime    string  `json:"datetime"`
	T           float64 `json:"t"`
	Tcc         float64 `json:"tcc"`
	WeatherDesc string  `json:"weather_desc"`
	Wd          string  `json:"wd"`
	Ws          float64 `json:"ws"`
	Hu          float64 `json:"hu"`
}

func (p cuacaPayload) toModel() (models.PrakiraanCuaca, error) {
	if p.Lokasi.Adm4 == "" {
		return models.PrakiraanCuaca{}, errors.New("bmkg: respons cuaca tidak berisi lokasi")
	}

	prakiraan := []models.CuacaPerWaktu{}

	for _, data := range p.Data {
		for _, hari := range data.Cuaca {
			for _, item := range hari {
				waktu, err := time.Parse(time.RFC3339, item.Datetime)
				if err != nil {
					return models.PrakiraanCuaca{}, fmt.Errorf("bmkg: datetime cuaca tidak valid: %w", err)
				}

				prakiraan = append(prakiraan, models.CuacaPerWaktu{
					Waktu:             waktu.UTC(),
					SuhuC:             item.T,
					KelembapanPersen:  int(item.Hu),
					Cuaca:             item.WeatherDesc,
					KecepatanAnginKmj: item.Ws,
					ArahAngin:         item.Wd,
					TutupanAwanPersen: int(item.Tcc),
				})
			}
		}
	}

	if len(prakiraan) == 0 {
		return models.PrakiraanCuaca{}, errors.New("bmkg: respons cuaca tidak berisi prakiraan")
	}

	return models.PrakiraanCuaca{
		Lokasi: models.LokasiCuaca{
			Kode:      p.Lokasi.Adm4,
			Desa:      p.Lokasi.Desa,
			Kecamatan: p.Lokasi.Kecamatan,
			Kota:      p.Lokasi.Kotkab,
			Provinsi:  p.Lokasi.Provinsi,
		},
		Prakiraan: prakiraan,
	}, nil
}
