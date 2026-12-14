package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

// KursTransaksi is Bank Indonesia's buy and sell rate for one currency on one business day.
// Beli and Jual are priced per Nominal units, which is 100 for JPY and 1 for the others.
type KursTransaksi struct {
	ID          int64           `json:"-"`
	MataUang    string          `json:"mata_uang"`
	Tanggal     date.Date       `json:"tanggal"`
	Nominal     int64           `json:"nominal"`
	Beli        numeric.Decimal `json:"beli"`
	Jual        numeric.Decimal `json:"jual"`
	DiambilPada time.Time       `json:"diambil_pada"`
	CreatedAt   time.Time       `json:"-"`
	UpdatedAt   time.Time       `json:"-"`
}

func (KursTransaksi) TableName() string {
	return "kurs_transaksi"
}
