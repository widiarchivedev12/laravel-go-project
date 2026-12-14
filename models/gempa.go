package models

import "time"

// Gempa is one earthquake reported by BMKG; each stored row is a Snapshot of the feed.
type Gempa struct {
	ID          int64     `json:"-"`
	TerjadiPada time.Time `json:"terjadi_pada"`
	Lintang     float64   `json:"lintang"`
	Bujur       float64   `json:"bujur"`
	Magnitudo   float64   `json:"magnitudo"`
	KedalamanKm float64   `json:"kedalaman_km"`
	Lokasi      string    `json:"lokasi"`
	Potensi     string    `json:"potensi"`
	Dirasakan   *string   `json:"dirasakan"`
	DiambilPada time.Time `json:"diambil_pada"`
	CreatedAt   time.Time `json:"-"`
	UpdatedAt   time.Time `json:"-"`
}

func (Gempa) TableName() string {
	return "gempa"
}
