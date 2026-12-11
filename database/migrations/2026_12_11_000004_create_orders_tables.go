package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrdersTable(ctx context.Context) error {
	return schema.Create(ctx, "orders", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("shop_id").Constrained().CascadeOnDelete()
		table.String("code").Length(8)
		table.String("customer_name")
		table.String("customer_phone").Default("")
		table.Enum("paper_size", "A4", "A3", "LEGAL")
		table.Enum("mode", "UNIFORM", "PER_FILE")
		table.Text("note").Nullable()
		table.Enum("status", "PENDING", "PRINTING", "READY", "COLLECTED", "CANCELLED").Default("PENDING")
		table.Enum("payment_status", "UNPAID", "PAID").Default("UNPAID")
		table.String("payment_method").Default("COUNTER")
		table.BigInteger("collage_sheets").Default(0)
		table.BigInteger("collage_paisa").Default(0)
		table.BigInteger("total_paisa")
		table.Timestamps()

		table.Unique("shop_id", "code")
		table.Index("shop_id", "status", "created_at")
	})
}

func createUploadsTable(ctx context.Context) error {
	return schema.Create(ctx, "uploads", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("shop_id").Constrained().CascadeOnDelete()
		table.ForeignUUID("order_id").Nullable().References("orders").NullOnDelete()
		table.String("original_name")
		table.String("path")
		table.String("content_type")
		table.BigInteger("size_bytes")
		table.BigInteger("page_count")
		table.Enum("kind", "document", "photo")
		table.Timestamps()

		table.Index("order_id")
	})
}

func createOrderItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "order_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignUUID("order_id").References("orders").CascadeOnDelete()
		table.ForeignUUID("upload_id").References("uploads").RestrictOnDelete()
		table.Enum("kind", "document", "collage_photo")
		table.BigInteger("copies").Default(1)
		table.Enum("color_mode", "BW", "COLOR")
		table.Enum("sides", "SINGLE", "DOUBLE")
		table.Enum("binding", "NONE", "STAPLE", "SPIRAL", "HARD").Default("NONE")
		table.BigInteger("page_count")
		table.BigInteger("subtotal_paisa")
		table.Timestamps()

		table.Index("order_id")
	})
}
