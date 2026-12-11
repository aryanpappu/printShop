package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPriceRulesTable(ctx context.Context) error {
	return schema.Create(ctx, "price_rules", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("shop_id").Constrained().CascadeOnDelete()
		table.Enum("paper_size", "A4", "A3", "LEGAL")
		table.Enum("color_mode", "BW", "COLOR")
		table.Enum("sides", "SINGLE", "DOUBLE")
		table.BigInteger("price_per_page")
		table.Timestamps()

		table.Unique("shop_id", "paper_size", "color_mode", "sides")
		table.Check("price_rules_price_check", "price_per_page >= 0")
	})
}

func createBindingPricesTable(ctx context.Context) error {
	return schema.Create(ctx, "binding_prices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("shop_id").Constrained().CascadeOnDelete()
		table.Enum("binding", "STAPLE", "SPIRAL", "HARD")
		table.BigInteger("price")
		table.Timestamps()

		table.Unique("shop_id", "binding")
		table.Check("binding_prices_price_check", "price >= 0")
	})
}
