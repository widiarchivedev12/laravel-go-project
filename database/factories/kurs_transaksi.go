package factories

import (
	"go.laravel.com/date"
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var KursTransaksi = factory.New(func(fake *factory.Faker) models.KursTransaksi {
	return models.KursTransaksi{
		MataUang:    "USD",
		Tanggal:     date.Of(fake.Now()),
		Nominal:     1,
		Beli:        numeric.MustParse("18330.88"),
		Jual:        numeric.MustParse("18515.12"),
		DiambilPada: fake.Now(),
	}
})
