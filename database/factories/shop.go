package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Shop = factory.New(func(fake *factory.Faker) models.Shop {
	return models.Shop{
		Slug: fake.Unique().Slug(),
		Name: fake.Company(),
	}
})
