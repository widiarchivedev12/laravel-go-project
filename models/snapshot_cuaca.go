package models

import "time"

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
