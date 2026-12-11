package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createShopPaymentSettingsTable keeps each shop's payment and bill
// settings: its Fonepay/bank QR image, which online wallets it offers, and
// the PAN/VAT number printed on its receipts. One row per shop, created the
// first time the owner saves any of them.
func createShopPaymentSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "shop_payment_settings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("shop_id").Constrained().CascadeOnDelete()
		table.String("pan_number").Length(20).Default("")
		table.Boolean("vat_registered").Default(false)
		table.String("qr_path").Nullable()
		table.String("qr_content_type").Length(32).Default("")
		table.Boolean("esewa_enabled").Default(false)
		table.Boolean("khalti_enabled").Default(false)
		table.Timestamps()

		table.Unique("shop_id")
	})
}

// createCreditAccountsTable holds a shop's udharo (credit) customers: offices,
// schools and regulars who pay monthly. The balance isn't stored here; it is
// the sum of the account's ledger entries.
func createCreditAccountsTable(ctx context.Context) error {
	return schema.Create(ctx, "credit_accounts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("shop_id").Constrained().CascadeOnDelete()
		table.String("name").Length(100)
		table.String("phone").Length(20).Default("")
		table.String("organisation").Length(100).Default("")
		// 0 means no limit.
		table.BigInteger("credit_limit_paisa").Default(0)
		table.Text("notes").Nullable()
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()

		table.Index("shop_id", "name")
		table.Check("credit_accounts_limit_check", "credit_limit_paisa >= 0 and credit_limit_paisa <= 100000000000")
	})
}

// addPaymentFieldsToOrdersTable records how an order was settled: when the
// customer said they paid by QR, when it was marked paid, its bill number
// (which runs per shop and per Nepali fiscal year) and the credit account it
// was charged to.
func addPaymentFieldsToOrdersTable(ctx context.Context) error {
	return schema.Alter(ctx, "orders", func(table *schema.Blueprint) {
		table.Timestamp("payment_claimed_at").Nullable()
		table.Timestamp("paid_at").Nullable()
		table.BigInteger("bill_number").Nullable()
		table.String("bill_fiscal_year").Length(7).Nullable()
		table.Timestamp("bill_issued_at").Nullable()
		table.ForeignID("credit_account_id").Nullable().Constrained().RestrictOnDelete()

		table.Unique("shop_id", "bill_fiscal_year", "bill_number")
		table.Index("credit_account_id")
	})
}

// createBillCountersTable hands out bill numbers: one row per shop and
// fiscal year, bumped atomically.
func createBillCountersTable(ctx context.Context) error {
	return schema.Create(ctx, "bill_counters", func(table *schema.Blueprint) {
		table.ForeignID("shop_id").Constrained().CascadeOnDelete()
		table.String("fiscal_year").Length(7)
		table.BigInteger("last_number").Default(0)
		table.Timestamps()

		table.Primary("shop_id", "fiscal_year")
	})
}

// createPaymentsTable records each online payment attempt (eSewa, Khalti).
// An order can have several attempts, but only one completed payment: a
// partial unique index makes a second completion fail even if two callbacks
// race past the order's row lock.
func createPaymentsTable(ctx context.Context) error {
	err := schema.Create(ctx, "payments", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("order_id").References("orders").CascadeOnDelete()
		table.ForeignID("shop_id").Constrained().CascadeOnDelete()
		table.Enum("provider", "esewa", "khalti")
		// reference is ours (eSewa's transaction_uuid, Khalti's
		// purchase_order_id); provider_ref is theirs (Khalti's pidx, eSewa's
		// transaction code).
		table.String("reference").Length(64)
		table.String("provider_ref").Length(64).Nullable()
		table.BigInteger("amount_paisa")
		table.Enum("status", "initiated", "completed", "failed", "duplicate").Default("initiated")
		table.JSONB("raw_response").Default("{}")
		table.Timestamp("completed_at").Nullable()
		table.Timestamps()

		table.Unique("provider", "reference")
		table.Unique("provider", "provider_ref")
		table.Index("order_id")
		table.Check("payments_amount_check", "amount_paisa > 0")
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, `create unique index payments_one_completed_per_order on payments (order_id) where status = 'completed'`)

	return err
}

// createCreditEntriesTable is the udharo ledger. amount_paisa is signed:
// a charge adds to what the customer owes, a payment or a reversal (an order
// taken off the account or cancelled) takes away from it. Entries are never
// edited; a mistake is put right with another entry.
func createCreditEntriesTable(ctx context.Context) error {
	return schema.Create(ctx, "credit_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("shop_id").Constrained().CascadeOnDelete()
		table.ForeignID("credit_account_id").Constrained().CascadeOnDelete()
		table.ForeignUUID("order_id").Nullable().References("orders").NullOnDelete()
		table.Enum("kind", "charge", "payment", "reversal")
		table.BigInteger("amount_paisa")
		table.String("method").Length(20).Default("")
		table.String("note").Default("")
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.Timestamps()

		table.Index("credit_account_id", "created_at")
		table.Check("credit_entries_amount_check",
			"(kind = 'charge' and amount_paisa > 0) or (kind in ('payment', 'reversal') and amount_paisa < 0)")
	})
}
