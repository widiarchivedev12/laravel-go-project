package commands

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/models"
)

const batchWilayah = 1000

// ImporWilayah loads kelurahan from a Kepmendagri code list with "kode,nama" rows at every level.
// BMKG's adm4 codes follow Kepmendagri 100.1.1-6117 of 2022, so import that edition.
type ImporWilayah struct{}

func (*ImporWilayah) Name() string        { return "wilayah:import" }
func (*ImporWilayah) Description() string { return "Import kelurahan from a Kepmendagri CSV file" }

func (*ImporWilayah) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "FILE", Description: "CSV file with kode,nama columns", Required: true},
	}
}

func (*ImporWilayah) Run(ctx context.Context, c *console.Console) error {
	wilayah, err := bacaWilayah(c.Args[0])
	if err != nil {
		return err
	}

	for start := 0; start < len(wilayah); start += batchWilayah {
		batch := wilayah[start:min(start+batchWilayah, len(wilayah))]

		if _, err := model.Upsert(ctx, batch, []string{"kode"}, "nama", "kecamatan", "kota", "provinsi"); err != nil {
			return err
		}
	}

	c.Successf("Imported %d wilayah.", len(wilayah))

	return nil
}

func bacaWilayah(path string) ([]models.Wilayah, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return nil, err
	}

	nama := make(map[string]string, len(rows))
	for _, row := range rows {
		if len(row) >= 2 {
			nama[strings.TrimSpace(row[0])] = strings.TrimSpace(row[1])
		}
	}

	var wilayah []models.Wilayah

	for kode, namaKelurahan := range nama {
		if strings.Count(kode, ".") != 3 {
			continue
		}

		segmen := strings.Split(kode, ".")
		provinsi := segmen[0]
		kota := provinsi + "." + segmen[1]
		kecamatan := kota + "." + segmen[2]

		for _, induk := range []string{provinsi, kota, kecamatan} {
			if nama[induk] == "" {
				return nil, fmt.Errorf("kode induk %s untuk %s tidak ada di file", induk, kode)
			}
		}

		wilayah = append(wilayah, models.Wilayah{
			Kode:      kode,
			Nama:      namaKelurahan,
			Kecamatan: nama[kecamatan],
			Kota:      nama[kota],
			Provinsi:  nama[provinsi],
		})
	}

	return wilayah, nil
}
