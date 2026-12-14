package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Wilayah = factory.New(func(fake *factory.Faker) models.Wilayah {
	return models.Wilayah{
		Kode:      "31.71.03.1001",
		Nama:      "Kemayoran",
		Kecamatan: "Kemayoran",
		Kota:      "Kota Administrasi Jakarta Pusat",
		Provinsi:  "DKI Jakarta",
	}
})
