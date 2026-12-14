package factories

import (
	"go.laravel.com/date"
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var Jisdor = factory.New(func(fake *factory.Faker) models.Jisdor {
	return models.Jisdor{
		Tanggal:     date.Of(fake.Now()),
		Nilai:       numeric.MustParse("18421.00"),
		DiambilPada: fake.Now(),
	}
})
