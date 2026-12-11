package models

import (
	"time"
	"uuid"

	"app/support/pages"
	"app/support/pricing"
)

type OrderStatus string

const (
	Pending   OrderStatus = "PENDING"
	Printing  OrderStatus = "PRINTING"
	Ready     OrderStatus = "READY"
	Collected OrderStatus = "COLLECTED"
	Cancelled OrderStatus = "CANCELLED"
)

var OpenStatuses = []OrderStatus{Pending, Printing, Ready}

// CanMoveTo keeps orders moving forward through the counter's workflow...
func (s OrderStatus) CanMoveTo(next OrderStatus) bool {
	switch s {
	case Pending:
		return next == Printing || next == Ready || next == Cancelled
	case Printing:
		return next == Ready || next == Cancelled || next == Pending
	case Ready:
		return next == Collected || next == Printing || next == Cancelled
	default:
		return false
	}
}

type PaymentStatus string

const (
	Unpaid PaymentStatus = "UNPAID"
	Paid   PaymentStatus = "PAID"
)

type OrderMode string

const (
	Uniform OrderMode = "UNIFORM"
	PerFile OrderMode = "PER_FILE"
)

type Order struct {
	ID            uuid.UUID         `json:"id"`
	ShopID        int64             `json:"shop_id"`
	Code          string            `json:"code"`
	CustomerName  string            `json:"customer_name"`
	CustomerPhone string            `json:"customer_phone" db:",default"`
	PaperSize     pricing.PaperSize `json:"paper_size"`
	Mode          OrderMode         `json:"mode"`
	Note          *string           `json:"note"`
	Status        OrderStatus       `json:"status" db:",default"`
	PaymentStatus PaymentStatus     `json:"payment_status" db:",default"`
	PaymentMethod string            `json:"payment_method" db:",default"`
	CollageSheets int64             `json:"collage_sheets" db:",default"`
	CollagePaisa  int64             `json:"collage_paisa" db:",default"`
	TotalPaisa    int64             `json:"total_paisa"`
	// Source is online for QR orders and counter for walk-in orders staff
	// enter themselves.
	Source    OrderSource `json:"source" db:",default"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`

	Shop  *Shop       `json:"shop,omitzero" model:"belongs_to"`
	Items []OrderItem `json:"items,omitzero" model:"has_many"`
	// ServiceLines are the non-print services on the order, such as lamination.
	ServiceLines []OrderServiceLine `json:"service_lines,omitzero" model:"has_many"`
}

type ItemKind string

const (
	DocumentItem ItemKind = "document"
	CollagePhoto ItemKind = "collage_photo"
)

type OrderItem struct {
	ID            int64             `json:"id"`
	OrderID       uuid.UUID         `json:"order_id"`
	UploadID      uuid.UUID         `json:"upload_id"`
	Kind          ItemKind          `json:"kind"`
	Copies        int64             `json:"copies"`
	ColorMode     pricing.ColorMode `json:"color_mode"`
	Sides         pricing.Sides     `json:"sides"`
	Binding       pricing.Binding   `json:"binding"`
	PageCount     int64             `json:"page_count"`
	SubtotalPaisa int64             `json:"subtotal_paisa"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`

	Upload *Upload `json:"upload,omitzero" model:"belongs_to"`
}

type Upload struct {
	ID           uuid.UUID  `json:"id"`
	ShopID       int64      `json:"shop_id"`
	OrderID      *uuid.UUID `json:"order_id"`
	OriginalName string     `json:"original_name"`
	Path         string     `json:"-"`
	ContentType  string     `json:"content_type"`
	SizeBytes    int64      `json:"size_bytes"`
	PageCount    int64      `json:"page_count"`
	Kind         pages.Kind `json:"kind"`
	// PurgedAt is when the retention job deleted the stored file. The row
	// stays so the order keeps its history, but the file can't be downloaded.
	PurgedAt  *time.Time `json:"purged_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}
