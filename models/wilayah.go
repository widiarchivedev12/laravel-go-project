package models

import "time"

type Wilayah struct {
	ID        int64     `json:"-"`
	Kode      string    `json:"kode"`
	Nama      string    `json:"nama"`
	Kecamatan string    `json:"kecamatan"`
	Kota      string    `json:"kota"`
	Provinsi  string    `json:"provinsi"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}

func (Wilayah) TableName() string {
	return "wilayah"
}
