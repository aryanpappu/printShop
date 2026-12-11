package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addDiscountsToShops gives each shop a student rate (a percentage off
// printed pages, 0 = none) and a list of bulk tiers.
func addDiscountsToShops(ctx context.Context) error {
	err := schema.Alter(ctx, "shops", func(table *schema.Blueprint) {
		table.Integer("student_discount_percent").Default(0)
		table.Check("shops_student_discount_check", "student_discount_percent >= 0 and student_discount_percent <= 90")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "discount_tiers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("shop_id").Constrained().CascadeOnDelete()
		table.BigInteger("min_pages")
		table.Integer("percent")
		table.Timestamps()

		table.Unique("shop_id", "min_pages")
		table.Check("discount_tiers_values_check", "min_pages >= 2 and min_pages <= 1000000 and percent >= 1 and percent <= 90")
	})
}

// addDiscountToOrders keeps the discount an order was given, so a later
// change to the shop's discounts never changes an old order.
func addDiscountToOrders(ctx context.Context) error {
	return schema.Alter(ctx, "orders", func(table *schema.Blueprint) {
		table.Boolean("student").Default(false)
		table.String("discount_kind").Length(20).Nullable()
		table.Integer("discount_percent").Default(0)
		table.BigInteger("discount_paisa").Default(0)

		table.Check("orders_discount_check", "discount_percent >= 0 and discount_percent <= 90 and discount_paisa >= 0")
	})
}

// createExpensesTable records what a shop spends, for the profit report.
func createExpensesTable(ctx context.Context) error {
	return schema.Create(ctx, "expenses", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("shop_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.Date("spent_on")
		table.Enum("category", "paper", "toner", "electricity", "rent", "salary", "repairs", "other")
		table.BigInteger("amount_paisa")
		table.String("note").Length(255).Nullable()
		table.Timestamps()

		table.Index("shop_id", "spent_on")
		table.Check("expenses_amount_check", "amount_paisa >= 1 and amount_paisa <= 1000000000")
	})
}

// addStatusToShops lets a shop that signed up itself wait for a platform
// admin's approval, and lets an admin suspend a shop. Every shop opened so
// far is active.
func addStatusToShops(ctx context.Context) error {
	return schema.Alter(ctx, "shops", func(table *schema.Blueprint) {
		table.Enum("status", "pending", "active", "suspended").Default("active")
		table.Index("status")
	})
}

// addTwoFactorToUsers holds each user's authenticator secret (encrypted with
// the app key), hashes of their one-time recovery codes, when they confirmed
// it, and the last time step used, so a code can't be used twice.
func addTwoFactorToUsers(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Text("two_factor_secret").Nullable()
		table.JSONB("two_factor_recovery_codes").Nullable()
		table.Timestamp("two_factor_confirmed_at").Nullable()
		table.BigInteger("two_factor_last_step").Nullable()
	})
}

// createAuditLogsTable records what staff did and when. It never holds a
// customer's phone number, and keeps only the first three parts of an IPv4
// address (the first three groups of IPv6).
func createAuditLogsTable(ctx context.Context) error {
	return schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("shop_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("action").Length(60)
		table.String("subject_type").Length(40).Nullable()
		table.String("subject_id").Length(64).Nullable()
		table.JSONB("details").Nullable()
		table.String("ip").Length(64).Nullable()
		table.Timestamp("created_at").UseCurrent()

		table.Index("shop_id", "created_at")
		table.Index("created_at")
		table.Index("user_id")
	})
}
