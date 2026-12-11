package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createShopsTable(ctx context.Context) error {
	return schema.Create(ctx, "shops", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Unique()
		table.String("name")
		table.String("address").Default("")
		table.String("phone").Default("")
		table.Boolean("accepting_orders").Default(true)
		table.BigInteger("collage_sheet_fee").Default(0)
		table.Timestamps()
	})
}
