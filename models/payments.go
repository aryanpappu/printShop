package models

import (
	"context"
	"time"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

// Payment methods an order can be settled with. Online orders start as
// MethodCounter (to pay at the counter); the rest say how the money came in.
const (
	MethodCounter = "COUNTER"
	MethodCash    = "CASH"
	MethodFonepay = "FONEPAY"
	MethodBank    = "BANK"
	MethodEsewa   = "ESEWA"
	MethodKhalti  = "KHALTI"
	// MethodAccount means the order was charged to a credit (udharo)
	// account: it is settled as far as the order goes, and the customer owes
	// the amount on their account until they pay it.
	MethodAccount = "ACCOUNT"
)

// ManualPaymentMethods are what staff may pick when they mark an order paid
// themselves.
var ManualPaymentMethods = []string{MethodCash, MethodFonepay, MethodBank}

// ShopPaymentSettings are a shop's payment and bill settings, one row per
// shop. A shop without a row has none of them set.
type ShopPaymentSettings struct {
	ID            int64  `json:"id"`
	ShopID        int64  `json:"shop_id"`
	PanNumber     string `json:"pan_number"`
	VatRegistered bool   `json:"vat_registered"`
	// QRPath is where the shop's own Fonepay/bank QR image is kept on the
	// private disk; it is only ever served through a route.
	QRPath        *string   `json:"-" db:"qr_path"`
	QRContentType string    `json:"-" db:"qr_content_type"`
	EsewaEnabled  bool      `json:"esewa_enabled"`
	KhaltiEnabled bool      `json:"khalti_enabled"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (ShopPaymentSettings) TableName() string { return "shop_payment_settings" }

// HasQR reports whether the shop has uploaded its payment QR.
func (s ShopPaymentSettings) HasQR() bool {
	return s.QRPath != nil && *s.QRPath != ""
}

type PaymentProvider string

const (
	Esewa  PaymentProvider = "esewa"
	Khalti PaymentProvider = "khalti"
)

type PaymentState string

const (
	PaymentInitiated PaymentState = "initiated"
	PaymentCompleted PaymentState = "completed"
	PaymentFailed    PaymentState = "failed"
	// PaymentDuplicate is money that came in for an order that was already
	// paid or cancelled. Staff refund it in the provider's merchant portal.
	PaymentDuplicate PaymentState = "duplicate"
)

// Payment is one online payment attempt for an order.
type Payment struct {
	ID          uuid.UUID       `json:"id"`
	OrderID     uuid.UUID       `json:"order_id"`
	ShopID      int64           `json:"shop_id"`
	Provider    PaymentProvider `json:"provider"`
	Reference   string          `json:"reference"`
	ProviderRef *string         `json:"provider_ref"`
	AmountPaisa int64           `json:"amount_paisa"`
	Status      PaymentState    `json:"status" db:",default"`
	// RawResponse is what the provider last answered, with nothing secret in
	// it, kept to settle disputes.
	RawResponse db.JSON[map[string]any] `json:"-"`
	CompletedAt *time.Time              `json:"completed_at"`
	CreatedAt   time.Time               `json:"created_at"`
	UpdatedAt   time.Time               `json:"updated_at"`
}

// CreditAccount is a shop's udharo (credit) customer. Its balance is the sum
// of its CreditEntry amounts.
type CreditAccount struct {
	ID           int64  `json:"id"`
	ShopID       int64  `json:"shop_id"`
	Name         string `json:"name"`
	Phone        string `json:"phone" db:",default"`
	Organisation string `json:"organisation" db:",default"`
	// CreditLimitPaisa is the most the account may owe; 0 is no limit.
	CreditLimitPaisa int64      `json:"credit_limit_paisa" db:",default"`
	Notes            *string    `json:"notes"`
	ArchivedAt       *time.Time `json:"archived_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type CreditEntryKind string

const (
	CreditCharge   CreditEntryKind = "charge"
	CreditPayment  CreditEntryKind = "payment"
	CreditReversal CreditEntryKind = "reversal"
)

// CreditEntry is one line of an account's ledger. AmountPaisa is positive
// for a charge and negative for a payment or a reversal.
type CreditEntry struct {
	ID              int64           `json:"id"`
	ShopID          int64           `json:"shop_id"`
	CreditAccountID int64           `json:"credit_account_id"`
	OrderID         *uuid.UUID      `json:"order_id"`
	Kind            CreditEntryKind `json:"kind"`
	AmountPaisa     int64           `json:"amount_paisa"`
	Method          string          `json:"method" db:",default"`
	Note            string          `json:"note" db:",default"`
	UserID          *int64          `json:"user_id"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// ManageCreditAccounts lets a shop's owner open, change and archive credit
// accounts. Staff may still charge orders to them and record payments.
func ManageCreditAccounts(shop *Shop) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.WorksAt(shop.ID) && user.Role == Owner)
	}
}
