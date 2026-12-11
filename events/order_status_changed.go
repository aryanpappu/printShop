package events

import (
	"uuid"

	"app/models"
)

// OrderStatusChanged is dispatched after staff move an order to a new status
// at the counter. It carries what its listeners need, so they never have to
// read the request.
type OrderStatusChanged struct {
	OrderID       uuid.UUID          `json:"order_id"`
	ShopID        int64              `json:"shop_id"`
	Code          string             `json:"code"`
	CustomerPhone string             `json:"-"`
	From          models.OrderStatus `json:"from"`
	To            models.OrderStatus `json:"to"`
}
