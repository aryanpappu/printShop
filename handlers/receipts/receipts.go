// Package receipts prints an order's bill: for staff from the order page or
// the queue, and for the customer from their status page once it's paid.
package receipts

import (
	"cmp"
	"net/http"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/shoporders"
	"app/models"
)

// ReceiptShop is the shop as its bills show it.
type ReceiptShop struct {
	Name          string `json:"name"`
	Address       string `json:"address"`
	Phone         string `json:"phone"`
	PanNumber     string `json:"pan_number"`
	VatRegistered bool   `json:"vat_registered"`
}

// Receipt is everything a printed bill shows.
type Receipt struct {
	Shop  ReceiptShop  `json:"shop"`
	Order models.Order `json:"order"`
	// BillNumber is like "2083/84-17": the fiscal year and the number in it.
	BillNumber string            `json:"bill_number"`
	Issued     actions.NepaliDay `json:"issued"`
	IssuedAt   time.Time         `json:"issued_at"`
	Placed     actions.NepaliDay `json:"placed"`
	// VATPaisa is the VAT included in the total, only for VAT-registered
	// shops; TaxablePaisa is the total without it.
	VATPaisa     int64  `json:"vat_paisa"`
	TaxablePaisa int64  `json:"taxable_paisa"`
	AccountName  string `json:"account_name"`
	Cancelled    bool   `json:"cancelled"`
}

// Staff is the receipt staff print from the order page or the queue. The
// first print gives the order its bill number.
func Staff(r *web.Request) *web.Response {
	order, err := shoporders.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	if order.Status == models.Cancelled && order.BillNumber == nil {
		return web.Abortf(http.StatusUnprocessableEntity, "A cancelled order has no bill.")
	}

	back, err := urls.Route(r, "shoporders.show", "order", order.ID)
	if err != nil {
		return web.Fail(err)
	}

	return render(r, order, back, true)
}

// Customer is the receipt on the customer's status page, once the order is
// paid. Its address carries the order's random ID like the status page.
func Customer(r *web.Request) *web.Response {
	order, err := model.Query[models.Order]().FromRoute(r, "order")
	if err != nil {
		return web.Fail(err)
	}
	if order.PaymentStatus != models.Paid || order.Status == models.Cancelled {
		return web.Abortf(http.StatusNotFound, "This order's receipt is ready once it's paid.")
	}

	back, err := urls.Route(r, "orders.show", "order", order.ID)
	if err != nil {
		return web.Fail(err)
	}

	return render(r, order, back, false)
}

func render(r *web.Request, order models.Order, back string, staff bool) *web.Response {
	order, err := actions.IssueBill(r, order)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Load(r, &order, "items.upload", "service_lines"); err != nil {
		return web.Fail(err)
	}
	slices.SortFunc(order.Items, func(a, b models.OrderItem) int { return cmp.Compare(a.ID, b.ID) })

	shop, err := model.Find[models.Shop](r, order.ShopID)
	if err != nil {
		return web.Fail(err)
	}
	settings, err := actions.PaymentSettings(r, shop.ID)
	if err != nil {
		return web.Fail(err)
	}

	receipt := Receipt{
		Shop: ReceiptShop{
			Name:          shop.Name,
			Address:       shop.Address,
			Phone:         shop.Phone,
			PanNumber:     settings.PanNumber,
			VatRegistered: settings.VatRegistered,
		},
		Order:     order,
		Placed:    actions.DayOf(order.CreatedAt),
		Cancelled: order.Status == models.Cancelled,
	}
	if order.BillNumber != nil && order.BillFiscalYear != nil {
		receipt.BillNumber = *order.BillFiscalYear + "-" + itoa(*order.BillNumber)
	}
	if order.BillIssuedAt != nil {
		receipt.IssuedAt = *order.BillIssuedAt
		receipt.Issued = actions.DayOf(*order.BillIssuedAt)
	}
	if settings.VatRegistered {
		receipt.VATPaisa = actions.IncludedVAT(order.TotalPaisa)
		receipt.TaxablePaisa = order.TotalPaisa - receipt.VATPaisa
	}
	if order.CreditAccountID != nil && staff {
		account, err := model.Query[models.CreditAccount]().WhereEq("shop_id", shop.ID).WhereEq("id", *order.CreditAccountID).First(r)
		if err == nil {
			receipt.AccountName = account.Name
		}
	}

	// A bill shows what was sold, not the customer's instructions.
	receipt.Order.Note = nil

	return inertia.Render("Receipts/Show", inertia.Props{
		"receipt":  receipt,
		"back_url": back,
		"staff":    staff,
	})
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
