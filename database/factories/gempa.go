package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Gempa = factory.New(func(fake *factory.Faker) models.Gempa {
	return models.Gempa{
		TerjadiPada: fake.Now(),
		Lintang:     3.00,
		Bujur:       126.81,
		Magnitudo:   5.4,
		KedalamanKm: 10,
		Lokasi:      "111 km Tenggara MELONGUANE-SULUT",
		Potensi:     "Tidak berpotensi tsunami",
		DiambilPada: fake.Now(),
	}
})
