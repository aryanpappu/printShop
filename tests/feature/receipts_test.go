package feature_test

import (
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/actions"
	"app/models"
	"app/support/nepalidate"
)

func receiptPath(order models.Order) string {
	return orderPath(order) + "/receipt"
}

// atNepalNoon is noon in Kathmandu on the AD day of a BS date.
func atNepalNoon(t *testing.T, bs string) time.Time {
	t.Helper()

	day, err := nepalidate.Parse(bs)
	if err != nil {
		t.Fatalf("parse %s: %v", bs, err)
	}
	ad, err := day.AD()
	if err != nil {
		t.Fatal(err)
	}

	return time.Date(ad.Year(), ad.Month(), ad.Day(), 12, 0, 0, 0, actions.ShopLocation)
}

func TestBillNumbersCountPerShopAndRestartEachFiscalYear(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	other := openShop(t, client)
	staff := staffOf(client, shop)
	otherStaff := staffOf(client, other)

	// The last day of fiscal year 2082/83 (Asar 32, 2083), then Shrawan 1.
	client.TravelTo(atNepalNoon(t, "2083-04-01").AddDate(0, 0, -1))
	// The clock stands still after TravelTo, so move it on between orders.
	first := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	client.Travel(time.Minute)
	second := placeOrder(t, client, shop, pdfFile("b.pdf", 1))
	client.Travel(time.Minute)
	elsewhere := placeOrder(t, client, other, pdfFile("c.pdf", 1))
	if first.ID == second.ID {
		t.Fatal("placed the same order twice")
	}

	client.ActingAs(&staff).Get(receiptPath(first)).AssertOK().
		AssertInertia("Receipts/Show").
		AssertProp("receipt.bill_number", "2082/83-1").
		AssertProp("receipt.issued.bs", "2083-03-32").
		AssertProp("staff", true)
	client.ActingAs(&staff).Get(receiptPath(second)).AssertProp("receipt.bill_number", "2082/83-2")
	client.ActingAs(&otherStaff).Get(receiptPath(elsewhere)).AssertProp("receipt.bill_number", "2082/83-1")

	// Printing again keeps the number.
	client.ActingAs(&staff).Get(receiptPath(first)).AssertProp("receipt.bill_number", "2082/83-1")

	client.TravelTo(atNepalNoon(t, "2083-04-01"))
	third := placeOrder(t, client, shop, pdfFile("d.pdf", 1))
	client.ActingAs(&staff).Get(receiptPath(third)).AssertProp("receipt.bill_number", "2083/84-1")

	// Staff can't print another shop's receipts.
	client.ActingAs(&staff).Get(receiptPath(elsewhere)).AssertNotFound()
}

func TestReceiptsShowTheShopAndOptionalVAT(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	updateOrder(t, client, order, db.Values{"total_paisa": 11300})

	client.ActingAs(&owner).Get(receiptPath(order)).
		AssertProp("receipt.shop.name", shop.Name).
		AssertProp("receipt.shop.vat_registered", false).
		AssertProp("receipt.vat_paisa", 0).
		AssertProp("receipt.order.note", nil)

	// VAT needs a PAN first.
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		PutJSON("/staff/settings/receipts", map[string]any{"pan_number": "", "vat_registered": true}).
		AssertUnprocessable().AssertInvalid("pan_number")
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		PutJSON("/staff/settings/receipts", map[string]any{"pan_number": "12345", "vat_registered": false}).
		AssertUnprocessable().AssertInvalidMessage("pan_number", "9 digits")
	client.ActingAs(&owner).WithoutRedirects().
		PutJSON("/staff/settings/receipts", map[string]any{"pan_number": "601234567", "vat_registered": true}).AssertValid()

	client.ActingAs(&owner).Get(receiptPath(order)).
		AssertProp("receipt.shop.pan_number", "601234567").
		AssertProp("receipt.shop.vat_registered", true).
		AssertProp("receipt.vat_paisa", 1300).
		AssertProp("receipt.taxable_paisa", 10000)
}

func TestCustomersSeeTheirReceiptOnceItsPaid(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	path := "/orders/" + order.ID.String() + "/receipt"

	client.Get(path).AssertNotFound()
	client.Get("/orders/"+order.ID.String()).AssertProp("payment.receipt_url", "")

	updateOrder(t, client, order, db.Values{"payment_status": models.Paid, "payment_method": models.MethodCash})
	client.Get(path).AssertOK().AssertInertia("Receipts/Show").AssertProp("staff", false).
		AssertProp("receipt.bill_number", "2083/84-1")
	client.Get("/orders/"+order.ID.String()).AssertProp("payment.receipt_url", "http://example.com"+path)

	updateOrder(t, client, order, db.Values{"status": models.Cancelled})
	client.Get(path).AssertNotFound()
}

func TestCancelledOrdersGetNoNewBill(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	staff := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	updateOrder(t, client, order, db.Values{"status": models.Cancelled})

	client.ActingAs(&staff).Get(receiptPath(order)).AssertUnprocessable()
	client.AssertDatabaseCount("bill_counters", 0)
}

func TestBillNumbersDontRepeatUnderLoad(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	staff := staffOf(client, shop)
	ctx := client.ActingAs(&staff).Context()
	orders := []models.Order{}
	for i := range 6 {
		orders = append(orders, placeOrder(t, client, shop, pdfFile("f"+strconv.Itoa(i)+".pdf", 1)))
	}

	done := make(chan error, len(orders))
	for _, order := range orders {
		go func() {
			_, err := actions.IssueBill(db.Concurrent(ctx), order)
			done <- err
		}()
	}
	for range orders {
		if err := <-done; err != nil {
			t.Fatalf("issue bill: %v", err)
		}
	}

	numbers, err := db.Select[struct {
		BillNumber int64 `db:"bill_number"`
	}](client.Context(), "select bill_number from orders where shop_id = ? order by bill_number", shop.ID)
	if err != nil {
		t.Fatal(err)
	}
	for i, row := range numbers {
		if row.BillNumber != int64(i+1) {
			t.Errorf("bill numbers = %v", numbers)
			break
		}
	}
}
