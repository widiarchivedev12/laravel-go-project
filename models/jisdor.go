package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

// Jisdor is Bank Indonesia's USD/IDR reference rate for one business day.
type Jisdor struct {
	ID          int64           `json:"-"`
	Tanggal     date.Date       `json:"tanggal"`
	Nilai       numeric.Decimal `json:"nilai"`
	DiambilPada time.Time       `json:"diambil_pada"`
	CreatedAt   time.Time       `json:"-"`
	UpdatedAt   time.Time       `json:"-"`
}

func (Jisdor) TableName() string {
	return "jisdor"
}
