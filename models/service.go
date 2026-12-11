package models

import (
	"context"
	"time"
	"uuid"

	"go.laravel.com/auth"
)

// ServiceUnit is what one quantity of a service means at the counter.
type ServiceUnit string

const (
	PerPage  ServiceUnit = "page"
	PerPiece ServiceUnit = "piece"
	PerSet   ServiceUnit = "set"
	PerPhoto ServiceUnit = "photo"
	PerHour  ServiceUnit = "hour"
	PerForm  ServiceUnit = "form"
)

var ServiceUnits = []ServiceUnit{PerPage, PerPiece, PerSet, PerPhoto, PerHour, PerForm}

// MaxServicePrice caps one unit of a service at Rs 100,000, so a typo can't
// make a total overflow.
const MaxServicePrice int64 = 10_000_000

// OrderSource says where an order came from: a customer's phone (the QR
// page) or staff at the counter.
type OrderSource string

const (
	Online  OrderSource = "online"
	Counter OrderSource = "counter"
)

// Service is one job a shop sells besides printing a customer's file, such as
// a photocopy of a paper, lamination or online form filling.
type Service struct {
	ID         int64       `json:"id"`
	ShopID     int64       `json:"shop_id"`
	Name       string      `json:"name"`
	Unit       ServiceUnit `json:"unit"`
	PricePaisa int64       `json:"price_paisa"`
	// Active is always written, so an inactive service is never saved as the
	// column's default.
	Active    bool      `json:"active"`
	SortOrder int64     `json:"sort_order" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// OrderServiceLine is a service on an order. The name, unit and price are
// copied when the order is placed, so later price changes or a deleted
// service never change an old order.
type OrderServiceLine struct {
	ID            int64       `json:"id"`
	OrderID       uuid.UUID   `json:"order_id"`
	ServiceID     *int64      `json:"service_id"`
	Name          string      `json:"name"`
	Unit          ServiceUnit `json:"unit"`
	UnitPaisa     int64       `json:"unit_paisa"`
	Quantity      int64       `json:"quantity"`
	SubtotalPaisa int64       `json:"subtotal_paisa"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
}

// ManageServices lets a shop's owner change its service catalogue.
func ManageServices(shopID int64) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.WorksAt(shopID) && user.Role == Owner)
	}
}
