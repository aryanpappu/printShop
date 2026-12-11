package migrations

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createServicesTable holds each shop's catalogue of jobs besides printing a
// customer's file, priced per unit in paisa.
func createServicesTable(ctx context.Context) error {
	return schema.Create(ctx, "services", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("shop_id").Constrained().CascadeOnDelete()
		table.String("name").Length(100)
		table.Enum("unit", "page", "piece", "set", "photo", "hour", "form")
		table.BigInteger("price_paisa")
		table.Boolean("active").Default(true)
		table.Integer("sort_order").Default(0)
		table.Timestamps()

		table.Index("shop_id", "sort_order")
		table.Check("services_price_check", "price_paisa >= 0 and price_paisa <= 10000000")
	})
}

// addSourceToOrdersTable tells QR orders apart from walk-in orders that staff
// enter at the counter. Every order placed so far came from the QR page.
func addSourceToOrdersTable(ctx context.Context) error {
	return schema.Alter(ctx, "orders", func(table *schema.Blueprint) {
		table.Enum("source", "online", "counter").Default("online")
	})
}

// createOrderServiceLinesTable keeps the services on an order, with the name
// and price copied at the time, so editing the catalogue never changes an
// old order.
func createOrderServiceLinesTable(ctx context.Context) error {
	return schema.Create(ctx, "order_service_lines", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignUUID("order_id").References("orders").CascadeOnDelete()
		table.ForeignID("service_id").Nullable().Constrained().NullOnDelete()
		table.String("name").Length(100)
		table.Enum("unit", "page", "piece", "set", "photo", "hour", "form")
		table.BigInteger("unit_paisa")
		table.BigInteger("quantity")
		table.BigInteger("subtotal_paisa")
		table.Timestamps()

		table.Index("order_id")
		table.Check("order_service_lines_amounts_check", "unit_paisa >= 0 and quantity >= 1 and subtotal_paisa >= 0")
	})
}

// addDefaultServicesToShops gives every shop opened before the catalogue
// existed the same starting services a new shop gets. Shops that already
// have services are left alone, so running it again changes nothing. The
// list is copied here on purpose: later changes to the defaults for new
// shops must not change what this migration did.
func addDefaultServicesToShops(ctx context.Context) error {
	defaults := []struct {
		name  string
		unit  string
		price int64
	}{
		{"Photocopy B&W A4", "page", 200},
		{"Photocopy colour A4", "page", 1000},
		{"Scan to PDF", "page", 1000},
		{"Lamination A4", "piece", 3000},
		{"Spiral binding (loose pages)", "set", 4000},
		{"PP-size photos (set of 8)", "set", 15000},
		{"Citizenship front and back on one A4", "piece", 1000},
		{"Online form filling (Lok Sewa, passport, DV)", "form", 10000},
	}

	values := make([]string, 0, len(defaults))
	args := make([]any, 0, 4*len(defaults))
	for i, service := range defaults {
		values = append(values, "(?::text, ?::text, ?::bigint, ?::integer)")
		args = append(args, service.name, service.unit, service.price, (i+1)*10)
	}

	_, err := db.Exec(ctx, `insert into services (shop_id, name, unit, price_paisa, active, sort_order, created_at, updated_at)
		select shops.id, d.name, d.unit, d.price, true, d.sort, now(), now()
		from shops cross join (values `+strings.Join(values, ", ")+`) as d(name, unit, price, sort)
		where not exists (select 1 from services where services.shop_id = shops.id)`, args...)

	return err
}
