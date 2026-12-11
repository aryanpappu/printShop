package actions

import (
	"context"
	"fmt"

	"go.laravel.com/model"

	"app/models"
)

// DefaultServices is the starting catalogue of a new shop: the everyday jobs
// of a Nepali photocopy shop besides printing a customer's file. Prices are
// in paisa and the owner changes them on the Services page.
func DefaultServices() []models.Service {
	defaults := []struct {
		name  string
		unit  models.ServiceUnit
		price int64
	}{
		{"Photocopy B&W A4", models.PerPage, 200},
		{"Photocopy colour A4", models.PerPage, 1000},
		{"Scan to PDF", models.PerPage, 1000},
		{"Lamination A4", models.PerPiece, 3000},
		{"Spiral binding (loose pages)", models.PerSet, 4000},
		{"PP-size photos (set of 8)", models.PerSet, 15000},
		{"Citizenship front and back on one A4", models.PerPiece, 1000},
		{"Online form filling (Lok Sewa, passport, DV)", models.PerForm, 10000},
	}

	services := make([]models.Service, 0, len(defaults))
	for i, d := range defaults {
		services = append(services, models.Service{
			Name: d.name, Unit: d.unit, PricePaisa: d.price, Active: true, SortOrder: int64(i+1) * 10,
		})
	}

	return services
}

// AddDefaultServices gives a shop the default catalogue, unless it already
// has services, so it is safe to call again.
func AddDefaultServices(ctx context.Context, shopID int64) error {
	has, err := model.Query[models.Service]().WhereEq("shop_id", shopID).Exists(ctx)
	if err != nil {
		return fmt.Errorf("add default services: %w", err)
	}
	if has {
		return nil
	}

	services := DefaultServices()
	for i := range services {
		services[i].ShopID = shopID
	}
	if err := model.CreateMany(ctx, services); err != nil {
		return fmt.Errorf("add default services: %w", err)
	}

	return nil
}
