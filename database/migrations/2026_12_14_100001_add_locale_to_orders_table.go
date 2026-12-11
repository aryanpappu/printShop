package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addLocaleToOrdersTable keeps the language an order was placed in (en or
// ne), so the "ready" SMS goes out in that language. Older orders are
// English.
func addLocaleToOrdersTable(ctx context.Context) error {
	return schema.Alter(ctx, "orders", func(table *schema.Blueprint) {
		table.String("locale").Length(2).Default("en")
		table.Check("orders_locale_check", "locale in ('en', 'ne')")
	})
}
