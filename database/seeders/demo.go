package seeders

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/actions"
	"app/models"
	"app/services"
	"app/support/pages"
	"app/support/pricing"
)

// ErrDemoEmailTaken means a demo login's email belongs to an account that
// isn't part of the demo shop, which the seeder refuses to touch.
var ErrDemoEmailTaken = errors.New("demo: an account outside the demo shop already uses a demo login's email")

// seedDemo opens the demo shop with its owner and staff logins and sample
// orders, if there's no demo shop yet. An existing demo shop is left as it
// is; demo:reset rebuilds it.
func seedDemo(ctx context.Context) error {
	exists, err := model.Query[models.Shop]().WhereEq("slug", services.DemoShopSlug).Exists(ctx)
	if err != nil || exists {
		return err
	}

	return db.Transaction(ctx, buildDemo)
}

// ResetDemo deletes the demo shop with everything visitors did there (orders,
// files, team members, settings) and builds it again: the shop, its owner
// and staff logins with the demo password, about ten open orders and a few
// weeks of history so the reports have something to show.
func ResetDemo(ctx context.Context) error {
	// A reset makes a hundred orders; they aren't news for the order log.
	ctx = event.Muted(ctx)

	var oldShopID int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		shop, err := model.Query[models.Shop]().WhereEq("slug", services.DemoShopSlug).LockForUpdate().First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		if err == nil {
			oldShopID = shop.ID
			if err := deleteShop(ctx, shop); err != nil {
				return err
			}
		}

		return buildDemo(ctx)
	})
	if err != nil {
		return err
	}

	// The rows are gone; now remove the old shop's files. A file that stays
	// behind takes space but is never served.
	if oldShopID != 0 {
		if err := storage.Use("local").DeleteDirectory(ctx, fmt.Sprintf("uploads/%d", oldShopID)); err != nil {
			return fmt.Errorf("demo: delete old files: %w", err)
		}
	}

	return nil
}

// deleteShop removes a shop and everything in it. Platform admins who also
// worked there keep their accounts.
func deleteShop(ctx context.Context, shop models.Shop) error {
	if _, err := model.Query[models.User]().WhereEq("shop_id", shop.ID).WhereEq("super_admin", true).
		Update(ctx, db.Values{"shop_id": nil}); err != nil {
		return fmt.Errorf("demo: keep admins: %w", err)
	}
	// Orders first (their items go with them), then the uploads the items
	// pointed at, then the shop with its prices and team.
	if _, err := model.Query[models.Order]().WhereEq("shop_id", shop.ID).Delete(ctx); err != nil {
		return fmt.Errorf("demo: delete orders: %w", err)
	}
	if _, err := model.Query[models.Upload]().WhereEq("shop_id", shop.ID).Delete(ctx); err != nil {
		return fmt.Errorf("demo: delete uploads: %w", err)
	}
	if err := model.Delete(ctx, &shop); err != nil {
		return fmt.Errorf("demo: delete shop: %w", err)
	}

	return nil
}

func buildDemo(ctx context.Context) error {
	demo := services.From(ctx).Demo
	if demo.Password == "" {
		return errors.New("demo: set SEED_OWNER_PASSWORD, or DEMO_MODE=true to use the public demo password")
	}

	shop := models.Shop{
		Slug:    services.DemoShopSlug,
		Name:    "Chhapo Demo Print Shop",
		Address: "New Road, Kathmandu",
		Phone:   "01-5555555",
	}
	if err := actions.OpenShop(ctx, &shop); err != nil {
		return err
	}

	hashed, err := hash.Make(ctx, demo.Password)
	if err != nil {
		return err
	}
	logins := []models.User{
		{Name: "Shop Owner", Email: demo.OwnerEmail, Role: models.Owner},
		{Name: "Counter Staff", Email: demo.StaffEmail, Role: models.Staff},
	}
	for _, login := range logins {
		if login.Email == "" {
			continue
		}
		taken, err := model.Query[models.User]().WhereEq("email", login.Email).Exists(ctx)
		if err != nil {
			return err
		}
		if taken {
			return fmt.Errorf("%w: %s", ErrDemoEmailTaken, login.Email)
		}
		login.ShopID = &shop.ID
		login.Password = hashed
		if err := model.Create(ctx, &login); err != nil {
			return fmt.Errorf("demo: create %s: %w", login.Email, err)
		}
	}

	return seedDemoOrders(ctx, shop)
}

var demoCustomers = []string{
	"Sita Sharma", "Ram Thapa", "Gita Adhikari", "Bikash Shrestha", "Anita Gurung",
	"Suman Karki", "Puja Maharjan", "Rajesh Yadav", "Sabina Tamang", "Nabin Rai",
	"Kabita Bhattarai", "Prakash Joshi", "Sarita Magar", "Dipendra Chaudhary", "Ritu Poudel",
}

var demoFiles = []string{
	"Lok Sewa notes.pdf", "Thesis final.pdf", "Citizenship copy.pdf", "Assignment 3.pdf",
	"Lab report.pdf", "CV.pdf", "Bank form.pdf", "Class 10 model questions.pdf", "Menu.pdf", "Invoice.pdf",
}

// seedDemoOrders adds about ten open orders across New, Printing and Ready,
// and 21 days of collected and cancelled ones. The same orders are made
// every time, so the demo looks the same after each reset.
func seedDemoOrders(ctx context.Context, shop models.Shop) error {
	rates, err := shop.Rates(ctx)
	if err != nil {
		return err
	}
	random := rand.New(rand.NewPCG(2026, 12))
	now := date.Now(ctx).UTC()
	disk := storage.Use("local")

	place := func(placed time.Time, status models.OrderStatus, payment models.PaymentStatus, keepFile bool) error {
		pageCount := int64(1 + random.IntN(40))
		copies := int64(1 + random.IntN(3))
		color := pricing.BlackAndWhite
		if random.IntN(4) == 0 {
			color = pricing.FullColor
		}
		sides := pricing.SingleSided
		if pageCount > 4 && random.IntN(2) == 0 {
			sides = pricing.DoubleSided
		}
		binding := pricing.NoBinding
		if pageCount > 20 && random.IntN(2) == 0 {
			binding = pricing.SpiralBinding
		}

		cost, err := rates.ItemCost(pricing.A4, pricing.Item{Pages: pageCount, Copies: copies, Color: color, Sides: sides, Binding: binding})
		if err != nil {
			return err
		}

		upload := models.Upload{
			ShopID:       shop.ID,
			OriginalName: demoFiles[random.IntN(len(demoFiles))],
			Path:         fmt.Sprintf("uploads/%d/demo-%d.pdf", shop.ID, random.Int64()),
			ContentType:  "application/pdf",
			PageCount:    pageCount,
			Kind:         pages.Document,
		}
		if keepFile {
			content := demoPDF(int(pageCount))
			if err := disk.Put(ctx, upload.Path, content); err != nil {
				return fmt.Errorf("demo: store file: %w", err)
			}
			upload.SizeBytes = int64(len(content))
		} else {
			// Finished orders' files are deleted by the retention job; the
			// demo history looks the same.
			upload.SizeBytes = 2048 * pageCount
			upload.PurgedAt = &placed
		}
		if err := model.Create(ctx, &upload); err != nil {
			return err
		}

		order := models.Order{
			ShopID:        shop.ID,
			Code:          demoCode(random),
			CustomerName:  demoCustomers[random.IntN(len(demoCustomers))],
			PaperSize:     pricing.A4,
			Mode:          models.Uniform,
			Status:        status,
			PaymentStatus: payment,
			TotalPaisa:    cost,
		}
		if err := model.Create(ctx, &order); err != nil {
			return err
		}
		item := models.OrderItem{
			OrderID: order.ID, UploadID: upload.ID, Kind: models.DocumentItem, Copies: copies,
			ColorMode: color, Sides: sides, Binding: binding, PageCount: pageCount, SubtotalPaisa: cost,
		}
		if err := model.Create(ctx, &item); err != nil {
			return err
		}

		finished := placed.Add(time.Duration(20+random.IntN(180)) * time.Minute)
		if status == models.Pending || status == models.Printing || status == models.Ready {
			finished = placed
		}
		values := db.Values{"created_at": placed, "updated_at": finished}
		if status == models.Ready || status == models.Collected {
			values["ready_notified_at"] = finished
		}
		if _, err := db.Table("orders").WhereEq("id", order.ID).Update(ctx, values); err != nil {
			return err
		}
		_, err = db.Table("uploads").WhereEq("id", upload.ID).
			Update(ctx, db.Values{"order_id": order.ID, "created_at": placed, "updated_at": placed})

		return err
	}

	open := []models.OrderStatus{
		models.Pending, models.Pending, models.Pending, models.Pending,
		models.Printing, models.Printing, models.Printing,
		models.Ready, models.Ready, models.Ready,
	}
	for i, status := range open {
		payment := models.Unpaid
		if status == models.Ready && i%2 == 0 {
			payment = models.Paid
		}
		placed := now.Add(-time.Duration(len(open)-i) * 9 * time.Minute)
		if err := place(placed, status, payment, true); err != nil {
			return err
		}
	}

	// Shop hours in Nepal time, 8 AM to 7 PM, for the last three weeks.
	for day := 1; day <= 21; day++ {
		opening := date.TodayIn(ctx, actions.ShopLocation).AddDays(-day).In(actions.ShopLocation).Add(8 * time.Hour)
		for range 3 + random.IntN(6) {
			placed := opening.Add(time.Duration(random.IntN(11*60)) * time.Minute).UTC()
			status, payment := models.Collected, models.Paid
			switch roll := random.IntN(20); {
			case roll == 0:
				status, payment = models.Cancelled, models.Unpaid
			case roll < 3:
				payment = models.Unpaid
			}
			if err := place(placed, status, payment, false); err != nil {
				return err
			}
		}
	}

	return nil
}

func demoCode(random *rand.Rand) string {
	const alphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	code := make([]byte, 5)
	for i := range code {
		code[i] = alphabet[random.IntN(len(alphabet))]
	}

	return string(code)
}

// demoPDF builds a small valid PDF with the given number of blank A4 pages,
// so staff can download the demo orders' files.
func demoPDF(count int) []byte {
	var buf bytes.Buffer
	offsets := []int{}
	object := func(body string) {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", len(offsets), body)
	}

	buf.WriteString("%PDF-1.4\n")
	object("<< /Type /Catalog /Pages 2 0 R >>")
	kids := ""
	for i := range count {
		kids += fmt.Sprintf("%d 0 R ", i+3)
	}
	object(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", kids, count))
	for range count {
		object("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] >>")
	}

	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, offset := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)

	return buf.Bytes()
}
