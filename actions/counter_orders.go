package actions

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/i18n"
	"app/support/pricing"
)

// ErrServiceUnavailable means a service on a counter order isn't in the
// shop's catalogue, or the owner has switched it off.
var ErrServiceUnavailable = errors.New("one or more services are no longer offered, please pick them again")

// WalkInName is the customer name of a counter order when staff leave it out.
const WalkInName = "Walk-in"

// CounterOrderRequest is a walk-in job that staff enter at the counter: any
// mix of services from the shop's catalogue and files to print.
type CounterOrderRequest struct {
	CustomerName  string
	CustomerPhone string
	PaperSize     pricing.PaperSize
	Note          *string
	Items         []ItemRequest
	Services      []ServiceRequest
	// Status is where the order starts: in the queue (Pending), Ready, or
	// already handed over (Collected).
	Status  models.OrderStatus
	PaidNow bool
	// Student gives the shop's student rate; staff checked the ID.
	Student bool
}

type ServiceRequest struct {
	ServiceID int64
	Quantity  int64
}

// PlaceCounterOrder records a walk-in order. Like an online order, every price
// comes from the shop's current rates and catalogue, never from the browser,
// and the services keep the name and price they had at the time.
func PlaceCounterOrder(ctx context.Context, shop models.Shop, req CounterOrderRequest) (models.Order, error) {
	if len(req.Items) == 0 && len(req.Services) == 0 {
		return models.Order{}, errors.New("place counter order: nothing to charge for")
	}
	if req.PaperSize == "" {
		req.PaperSize = pricing.A4
	}

	var order models.Order
	err := db.Transaction(ctx, func(ctx context.Context) error {
		serviceLines, servicesTotal, err := priceServices(ctx, shop.ID, req.Services)
		if err != nil {
			return err
		}

		var itemLines []models.OrderItem
		itemsTotal := int64(0)
		var claimed []models.Upload
		discount := pricing.Discount{}
		if len(req.Items) > 0 {
			rates, err := shop.Rates(ctx)
			if err != nil {
				return fmt.Errorf("place counter order: load rates: %w", err)
			}

			uploads, err := claimableUploads(ctx, shop.ID, req.Items, nil)
			if err != nil {
				return err
			}
			claimed = mapValues(uploads)

			itemLines, _, err = priceItems(rates, req.PaperSize, req.Items, uploads)
			if err != nil {
				return err
			}
			// Sum again with checked arithmetic, so a huge binding price
			// can never wrap the total round to a small or negative one.
			for _, line := range itemLines {
				if itemsTotal, err = pricing.Add(itemsTotal, line.SubtotalPaisa); err != nil {
					return err
				}
			}
			if discount, err = orderDiscount(rates, req.PaperSize, itemLines, req.Student); err != nil {
				return err
			}
		}

		total, err := pricing.Add(itemsTotal, servicesTotal)
		if err != nil {
			return err
		}

		code, err := newOrderCode(ctx, shop.ID)
		if err != nil {
			return err
		}

		status := req.Status
		if status == "" {
			status = models.Pending
		}
		payment := models.Unpaid
		method := "COUNTER"
		if req.PaidNow {
			payment = models.Paid
			method = "CASH"
		}

		order = models.Order{
			ShopID:        shop.ID,
			Code:          code,
			CustomerName:  cmp.Or(strings.TrimSpace(req.CustomerName), WalkInName),
			CustomerPhone: strings.TrimSpace(req.CustomerPhone),
			PaperSize:     req.PaperSize,
			Mode:          models.PerFile,
			Note:          req.Note,
			Status:        status,
			PaymentStatus: payment,
			PaymentMethod: method,
			TotalPaisa:    total,
			Source:        models.Counter,

			Locale: string(i18n.MessageLocale(ctx)),
		}
		applyDiscount(&order, req.Student, discount)
		if err := model.Create(ctx, &order); err != nil {
			return fmt.Errorf("place counter order: create: %w", err)
		}

		if len(itemLines) > 0 {
			for i := range itemLines {
				itemLines[i].OrderID = order.ID
			}
			if err := model.CreateMany(ctx, itemLines); err != nil {
				return fmt.Errorf("place counter order: items: %w", err)
			}
			_, err := model.Query[models.Upload]().
				WhereIn("id", model.Keys(claimed)).
				Update(ctx, db.Values{"order_id": order.ID})
			if err != nil {
				return fmt.Errorf("place counter order: claim files: %w", err)
			}
		}

		if len(serviceLines) > 0 {
			for i := range serviceLines {
				serviceLines[i].OrderID = order.ID
			}
			if err := model.CreateMany(ctx, serviceLines); err != nil {
				return fmt.Errorf("place counter order: services: %w", err)
			}
		}

		return nil
	})
	if err != nil {
		return models.Order{}, err
	}

	return order, nil
}

// priceServices copies each requested service from the shop's active
// catalogue and prices it with overflow-safe arithmetic.
func priceServices(ctx context.Context, shopID int64, requests []ServiceRequest) ([]models.OrderServiceLine, int64, error) {
	if len(requests) == 0 {
		return nil, 0, nil
	}

	ids := make([]int64, 0, len(requests))
	for _, req := range requests {
		ids = append(ids, req.ServiceID)
	}

	found, err := model.Query[models.Service]().
		WhereEq("shop_id", shopID).
		WhereEq("active", true).
		WhereIn("id", ids).
		Get(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("place counter order: load services: %w", err)
	}

	services := make(map[int64]models.Service, len(found))
	for _, service := range found {
		services[service.ID] = service
	}

	lines := make([]models.OrderServiceLine, 0, len(requests))
	total := int64(0)
	for _, req := range requests {
		service, ok := services[req.ServiceID]
		if !ok {
			return nil, 0, ErrServiceUnavailable
		}

		cost, err := pricing.ServiceCost(service.PricePaisa, req.Quantity)
		if err != nil {
			return nil, 0, err
		}
		if total, err = pricing.Add(total, cost); err != nil {
			return nil, 0, err
		}

		lines = append(lines, models.OrderServiceLine{
			ServiceID:     new(service.ID),
			Name:          service.Name,
			Unit:          service.Unit,
			UnitPaisa:     service.PricePaisa,
			Quantity:      req.Quantity,
			SubtotalPaisa: cost,
		})
	}

	return lines, total, nil
}
