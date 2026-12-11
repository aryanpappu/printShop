package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addReadyNotifiedAtToOrdersTable records when the customer was texted that
// their order is ready, so an order moved back to printing and marked ready
// again isn't texted twice. Orders that were already ready are marked as
// texted.
func addReadyNotifiedAtToOrdersTable(ctx context.Context) error {
	err := schema.Alter(ctx, "orders", func(table *schema.Blueprint) {
		table.Timestamp("ready_notified_at").Nullable()
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, "update orders set ready_notified_at = updated_at where status in ('READY', 'COLLECTED')")

	return err
}

// addPriceChecks stops an order total from ever being negative (an
// overflowing multiplication once produced one) and caps page and binding
// prices at Rs 10,000, as the settings page does. NOT VALID checks new and
// changed rows without failing on old ones.
func addPriceChecks(ctx context.Context) error {
	statements := []string{
		"alter table orders add constraint orders_total_paisa_check check (total_paisa >= 0) not valid",
		"alter table binding_prices add constraint binding_prices_price_max_check check (price <= 1000000) not valid",
		"alter table price_rules add constraint price_rules_price_max_check check (price_per_page <= 1000000) not valid",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
