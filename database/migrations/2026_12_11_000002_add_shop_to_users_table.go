package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addShopToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.ForeignID("shop_id").Nullable().Constrained().CascadeOnDelete()
		table.Enum("role", "owner", "staff").Default("staff")
	})
}
