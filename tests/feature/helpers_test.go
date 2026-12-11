package feature_test

import (
	"bytes"
	"fmt"
	"testing"
	"uuid"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// newClient boots the app with a throwaway local disk so uploads never touch
// real storage.
func newClient(t *testing.T) *laraveltest.Client {
	t.Helper()

	return tests.New(t, laraveltest.FakeDisk("local"))
}

// openShop creates a shop with the default price list, as the app does.
func openShop(t *testing.T, client *laraveltest.Client, states ...func(*models.Shop)) models.Shop {
	t.Helper()

	shop := client.Make(factories.Shop, states...)
	if err := actions.OpenShop(client.Context(), &shop); err != nil {
		t.Fatalf("open shop: %v", err)
	}

	return shop
}

func closed(shop *models.Shop) {
	shop.AcceptingOrders = new(false)
}

// staffOf creates a user who works at shop.
func staffOf(client *laraveltest.Client, shop models.Shop, states ...func(*models.User)) models.User {
	states = append([]func(*models.User){func(u *models.User) { u.ShopID = new(shop.ID) }}, states...)

	return client.Create(factories.User, states...)
}

// ownerOf creates the owner of shop.
func ownerOf(client *laraveltest.Client, shop models.Shop) models.User {
	return client.Create(factories.User.State(factories.ShopOwner), func(u *models.User) { u.ShopID = new(shop.ID) })
}

// pdf builds a minimal, valid PDF with the given number of blank A4 pages and
// a correct cross-reference table.
func pdf(pages int) []byte {
	var buf bytes.Buffer
	offsets := []int{}
	object := func(body string) {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", len(offsets), body)
	}

	buf.WriteString("%PDF-1.4\n")
	object("<< /Type /Catalog /Pages 2 0 R >>")

	kids := ""
	for i := range pages {
		kids += fmt.Sprintf("%d 0 R ", i+3)
	}
	object(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", kids, pages))
	for range pages {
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

func pdfFile(name string, pages int) webtest.File {
	return webtest.File{Field: "file", Name: name, Content: pdf(pages)}
}

func photoFile(name string) webtest.File {
	return webtest.FakeImage("file", name, 40, 30)
}

type uploaded struct {
	ID        uuid.UUID `json:"id"`
	PageCount int64     `json:"page_count"`
	Kind      string    `json:"kind"`
}

// upload sends a file to a shop through the API and returns the new upload.
func upload(t *testing.T, client *laraveltest.Client, shop models.Shop, file webtest.File) uploaded {
	t.Helper()

	res := client.WithHeader("Accept", "application/json").Upload("/api/shops/"+shop.Slug+"/uploads", nil, file).AssertCreated()

	return res.JSON[uploaded]()
}

type item struct {
	UploadID  uuid.UUID `json:"upload_id"`
	Copies    int64     `json:"copies"`
	ColorMode string    `json:"color_mode"`
	Sides     string    `json:"sides"`
	Binding   string    `json:"binding"`
}

func orderBody(mode string, items []item, collage []uuid.UUID) map[string]any {
	if items == nil {
		items = []item{}
	}
	if collage == nil {
		collage = []uuid.UUID{}
	}

	return map[string]any{
		"customer_name":      "Sita Sharma",
		"customer_phone":     "9800000000",
		"paper_size":         "A4",
		"mode":               mode,
		"note":               "Please print quickly",
		"items":              items,
		"collage_upload_ids": collage,
	}
}

// latestOrder loads the newest order of a shop with its items.
func latestOrder(t *testing.T, client *laraveltest.Client, shop models.Shop) models.Order {
	t.Helper()

	order, err := model.Query[models.Order]().With("items").WhereEq("shop_id", shop.ID).Latest("created_at").First(client.Context())
	if err != nil {
		t.Fatalf("load order: %v", err)
	}

	return order
}

// placeOrder places a one-file order through the app's action and returns it.
func placeOrder(t *testing.T, client *laraveltest.Client, shop models.Shop, file webtest.File) models.Order {
	t.Helper()

	up := upload(t, client, shop, file)
	client.WithoutRedirects().PostJSON("/s/"+shop.Slug+"/orders", orderBody("PER_FILE", []item{
		{UploadID: up.ID, Copies: 1, ColorMode: "BW", Sides: "SINGLE", Binding: "NONE"},
	}, nil)).AssertRedirectContains("/orders/")

	return latestOrder(t, client, shop)
}
