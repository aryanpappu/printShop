package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSuperAdminToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("super_admin").Default(false)
	})
}
