package models

import (
	"time"

	"go.laravel.com/db"
)

type SnapshotCuaca struct {
	ID          int64                   `json:"-"`
	KodeWilayah string                  `json:"kode_wilayah"`
	Data        db.JSON[PrakiraanCuaca] `json:"data"`
	DiambilPada time.Time               `json:"diambil_pada"`
	CreatedAt   time.Time               `json:"-"`
	UpdatedAt   time.Time               `json:"-"`
}

func (SnapshotCuaca) TableName() string {
	return "snapshot_cuaca"
}

type PrakiraanCuaca struct {
	Lokasi    LokasiCuaca     `json:"lokasi"`
	Prakiraan []CuacaPerWaktu `json:"prakiraan"`
}

type LokasiCuaca struct {
	Kode      string `json:"kode"`
	Desa      string `json:"desa"`
	Kecamatan string `json:"kecamatan"`
	Kota      string `json:"kota"`
	Provinsi  string `json:"provinsi"`
}

type CuacaPerWaktu struct {
	Waktu             time.Time `json:"waktu"`
	SuhuC             float64   `json:"suhu_c"`
	KelembapanPersen  int       `json:"kelembapan_persen"`
	Cuaca             string    `json:"cuaca"`
	KecepatanAnginKmj float64   `json:"kecepatan_angin_kmj"`
	ArahAngin         string    `json:"arah_angin"`
	TutupanAwanPersen int       `json:"tutupan_awan_persen"`
}
