package feature_test

import (
	"archive/zip"
	"bytes"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/support/office/officetest"
)

// Word/PowerPoint uploads (N6), page ranges (N7) and passport-size photo
// sheets (N5).

// requireSoffice skips a test that converts a real file where LibreOffice
// isn't installed (CI installs it).
func requireSoffice(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("soffice"); err != nil {
		t.Skip("LibreOffice (soffice) isn't installed; install libreoffice-writer-nogui and libreoffice-impress-nogui to run this test")
	}
}

type officeUpload struct {
	ID          uuid.UUID `json:"id"`
	PageCount   int64     `json:"page_count"`
	Kind        string    `json:"kind"`
	Status      string    `json:"status"`
	ContentType string    `json:"content_type"`
}

func uploadOffice(t *testing.T, client *laraveltest.Client, shop models.Shop, name string, data []byte) officeUpload {
	t.Helper()

	return client.WithHeader("Accept", "application/json").
		Upload("/api/shops/"+shop.Slug+"/uploads", nil, webtest.File{Field: "file", Name: name, Content: data}).
		AssertCreated().
		JSON[officeUpload]()
}

func docItem(id uuid.UUID, pageRange string) map[string]any {
	return map[string]any{
		"upload_id": id, "copies": 1, "color_mode": "BW", "sides": "SINGLE", "binding": "NONE", "page_range": pageRange,
	}
}

func orderWith(items []map[string]any, extra map[string]any) map[string]any {
	body := orderBody("PER_FILE", nil, nil)
	body["items"] = items
	for key, value := range extra {
		body[key] = value
	}

	return body
}

func TestAWordFileIsConvertedToAPDFAndPricedByItsPages(t *testing.T) {
	requireSoffice(t)
	client := newClient(t)
	shop := openShop(t, client)
	staff := staffOf(client, shop)

	// The sync queue in tests converts it before the upload answers.
	doc := uploadOffice(t, client, shop, "Essay.docx", officetest.Docx("One", "Two", "Three"))
	if doc.Status != "ready" || doc.PageCount != 3 || doc.Kind != "document" {
		t.Fatalf("upload = %+v, want a ready 3-page document", doc)
	}
	stored := storedUpload(t, client, doc.ID)
	if stored.PDFPath == nil || stored.ContentType != "application/vnd.openxmlformats-officedocument.wordprocessingml.document" {
		t.Fatalf("stored = %+v", stored)
	}
	client.Disk("local").AssertExists(*stored.PDFPath).AssertExists(stored.Path)

	// The order page polls it and draws its thumbnail from the PDF.
	client.WithHeader("Accept", "application/json").Get("/api/shops/"+shop.Slug+"/uploads/"+doc.ID.String()).
		AssertOK().AssertJSONPath("status", "ready").AssertJSONPath("page_count", 3)
	client.Get("/api/shops/"+shop.Slug+"/uploads/"+doc.ID.String()+"/pdf").
		AssertOK().AssertHeader("Content-Type", "application/pdf")

	client.WithoutRedirects().PostJSON("/s/"+shop.Slug+"/orders", orderWith([]map[string]any{docItem(doc.ID, "2-3")}, nil)).
		AssertRedirectContains("/orders/")
	order := latestOrder(t, client, shop)
	client.AssertDatabaseHas("order_items", db.Values{"order_id": order.ID, "page_count": 2, "page_range": "2-3", "subtotal_paisa": 400})

	item := order.Items[0]
	files := "/staff/orders/" + order.ID.String() + "/files/" + strconv.FormatInt(item.ID, 10)
	pdfRes := client.ActingAs(&staff).Get(files).AssertOK().AssertDownload("Essay.pdf")
	if !strings.HasPrefix(pdfRes.Body, "%PDF") {
		t.Fatal("the default download isn't the PDF")
	}
	client.ActingAs(&staff).Get(files + "?original=1").AssertOK().AssertDownload("Essay.docx")

	zipRes := client.ActingAs(&staff).Get("/staff/orders/" + order.ID.String() + "/files.zip").AssertOK()
	names := zipNames(t, zipRes.Body)
	if strings.Join(names, "|") != "01 Essay.pdf|originals/01 Essay.docx|PRINT SETTINGS.txt" {
		t.Fatalf("zip = %v", names)
	}

	// The preview is only for files not yet on an order.
	client.Get("/api/shops/" + shop.Slug + "/uploads/" + doc.ID.String() + "/pdf").AssertNotFound()
}

func TestAPowerPointFileIsConvertedWithASlidePerPage(t *testing.T) {
	requireSoffice(t)
	client := newClient(t)
	shop := openShop(t, client)

	deck := uploadOffice(t, client, shop, "Slides.pptx", officetest.Pptx("Hello", "World"))
	if deck.Status != "ready" || deck.PageCount != 2 {
		t.Fatalf("upload = %+v, want a ready 2-page document", deck)
	}
}

func TestOfficeFilesAreRefusedWhenConversionIsOff(t *testing.T) {
	for name, env := range map[string]map[string]string{
		"switched off":       {"OFFICE_CONVERSION": "false"},
		"not installed here": {"SOFFICE_PATH": "/nonexistent/soffice"},
	} {
		t.Run(name, func(t *testing.T) {
			client := newClientWith(t, laraveltest.Env(env))
			shop := openShop(t, client)

			client.WithHeader("Accept", "application/json").
				Upload("/api/shops/"+shop.Slug+"/uploads", nil, webtest.File{Field: "file", Name: "Essay.docx", Content: officetest.Docx("One")}).
				AssertUnprocessable().
				AssertJSONPath("errors.file.0", "This shop can't open Word or PowerPoint files. Please save the file as a PDF and upload that.")
			client.AssertDatabaseEmpty("uploads")

			client.Get("/s/"+shop.Slug).AssertOK().AssertProp("office_files", false)
		})
	}
}

func TestZipFilesThatArentDocumentsAreRefused(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	for name, data := range map[string][]byte{
		"notes.zip":  officetest.Zip(map[string]string{"notes.txt": "hello"}, []string{"notes.txt"}),
		"sheet.docx": officetest.Zip(map[string]string{"[Content_Types].xml": "<Types/>", "xl/workbook.xml": "<x/>"}, []string{"[Content_Types].xml", "xl/workbook.xml"}),
	} {
		client.WithHeader("Accept", "application/json").
			Upload("/api/shops/"+shop.Slug+"/uploads", nil, webtest.File{Field: "file", Name: name, Content: data}).
			AssertUnprocessable().
			AssertInvalid("file")
	}
	client.AssertDatabaseEmpty("uploads")
}

func setUploadStatus(t *testing.T, client *laraveltest.Client, id uuid.UUID, values db.Values) {
	t.Helper()
	if _, err := model.Query[models.Upload]().WhereEq("id", id).Update(client.Context(), values); err != nil {
		t.Fatal(err)
	}
}

func TestAnOrderWaitsUntilEveryFileIsConverted(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	doc := upload(t, client, shop, pdfFile("a.pdf", 2))
	setUploadStatus(t, client, doc.ID, db.Values{"status": models.UploadConverting})

	client.PostJSON("/s/"+shop.Slug+"/orders", orderWith([]map[string]any{docItem(doc.ID, "")}, nil)).
		AssertUnprocessable().
		AssertInvalid("items")
	client.AssertDatabaseEmpty("orders")

	setUploadStatus(t, client, doc.ID, db.Values{"status": models.UploadFailed, "failure": "Couldn't convert."})
	client.PostJSON("/s/"+shop.Slug+"/orders", orderWith([]map[string]any{docItem(doc.ID, "")}, nil)).
		AssertUnprocessable()
	client.AssertDatabaseEmpty("orders")
}

func TestPollingAnUploadIsScopedToItsShopAndGivesUpOnStaleConversions(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	other := openShop(t, client)
	doc := upload(t, client, shop, pdfFile("a.pdf", 2))
	setUploadStatus(t, client, doc.ID, db.Values{"status": models.UploadConverting})
	path := "/api/shops/" + shop.Slug + "/uploads/" + doc.ID.String()

	client.WithHeader("Accept", "application/json").Get("/api/shops/" + other.Slug + "/uploads/" + doc.ID.String()).AssertNotFound()
	client.WithHeader("Accept", "application/json").Get(path).AssertOK().AssertJSONPath("status", "converting")
	// Nothing to preview until it's converted.
	client.Get(path + "/pdf").AssertNotFound()

	client.Travel(20 * time.Minute)
	client.WithHeader("Accept", "application/json").Get(path).
		AssertOK().
		AssertJSONPath("status", "failed").
		AssertJSONPathWhere[string]("failure", func(s string) bool { return s != "" })
}

func TestPageRangesPriceOnlyThePagesPrinted(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	staff := staffOf(client, shop)
	doc := upload(t, client, shop, pdfFile("Book.pdf", 10))
	other := upload(t, client, shop, pdfFile("Notes.pdf", 4))

	// Uniform mode keeps each file's own range.
	body := orderWith([]map[string]any{docItem(doc.ID, " 8, 1-3,2 "), docItem(other.ID, "all")}, map[string]any{"mode": "UNIFORM"})
	client.WithoutRedirects().PostJSON("/s/"+shop.Slug+"/orders", body).AssertRedirectContains("/orders/")
	order := latestOrder(t, client, shop)

	client.AssertDatabaseHas("order_items", db.Values{"upload_id": doc.ID, "page_count": 4, "page_range": "1-3, 8", "subtotal_paisa": 800})
	client.AssertDatabaseHas("order_items", db.Values{"upload_id": other.ID, "page_count": 4, "page_range": nil, "subtotal_paisa": 800})

	client.ActingAs(&staff).Get("/staff/orders/" + order.ID.String()).
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Where("order.items", func(items []any) bool {
				for _, it := range items {
					if row, ok := it.(map[string]any); ok && row["page_range"] == "1-3, 8" {
						return true
					}
				}

				return false
			})
		})

	res := client.ActingAs(&staff).Get("/staff/orders/" + order.ID.String() + "/files.zip").AssertOK()
	if !strings.Contains(zipText(t, res.Body, "PRINT SETTINGS.txt"), "pages 1-3, 8 (4 page(s))") {
		t.Fatal("the ZIP's print settings don't list the page range")
	}
}

func TestPageRangesAreCheckedAgainstTheFile(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	doc := upload(t, client, shop, pdfFile("Book.pdf", 5))
	short := upload(t, client, shop, pdfFile("Short.pdf", 2))

	client.PostJSON("/s/"+shop.Slug+"/orders", orderWith([]map[string]any{docItem(doc.ID, "1-2"), docItem(short.ID, "3")}, nil)).
		AssertUnprocessable().
		AssertInvalid("items.1.page_range").
		AssertJSONPath("message", "This file has only 2 pages, so there's no page 3.")

	for _, bad := range []string{"5-2", "x", "0", strings.Repeat("1,", 120)} {
		client.PostJSON("/s/"+shop.Slug+"/orders", orderWith([]map[string]any{docItem(doc.ID, bad)}, nil)).
			AssertUnprocessable().
			AssertInvalid("items.0.page_range")
	}
	client.AssertDatabaseEmpty("orders")
}

func ppBody(id uuid.UUID, perSheet, sheets int) map[string]any {
	return orderWith(nil, map[string]any{"pp_photo": map[string]any{"upload_id": id, "per_sheet": perSheet, "sheets": sheets}})
}

func TestCustomersOrderPassportSizePhotoSheets(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	staff := staffOf(client, shop)
	other := staffOf(client, openShop(t, client))
	photo := upload(t, client, shop, webtest.FakeImage("file", "me.png", 600, 800))

	client.WithoutRedirects().PostJSON("/s/"+shop.Slug+"/orders", ppBody(photo.ID, 16, 2)).AssertRedirectContains("/orders/")
	order := latestOrder(t, client, shop)

	// 16 a sheet is two sets of 8, at the default Rs 150 a set.
	client.AssertDatabaseHas("order_items", db.Values{
		"order_id": order.ID, "upload_id": photo.ID, "kind": "pp_photo", "copies": 2, "photos_per_sheet": 16, "subtotal_paisa": 60000,
	})
	if order.TotalPaisa != 60000 {
		t.Fatalf("total = %d, want 60000", order.TotalPaisa)
	}

	item := order.Items[0]
	sheet := "/staff/orders/" + order.ID.String() + "/pp-sheets/" + strconv.FormatInt(item.ID, 10)
	res := client.ActingAs(&staff).Get(sheet).AssertOK().AssertDownload(order.Code + "-pp-photos-16x2.pdf")
	if !strings.HasPrefix(res.Body, "%PDF-") || strings.Count(res.Body, "/Type /Page\n") != 2 && strings.Count(res.Body, "/Type /Page ") != 2 {
		t.Fatalf("not a two-page PDF: %.40q", res.Body)
	}
	client.ActingAs(&other).Get(sheet).AssertNotFound()

	names := zipNames(t, client.ActingAs(&staff).Get("/staff/orders/"+order.ID.String()+"/files.zip").AssertOK().Body)
	if strings.Join(names, "|") != "pp-photos/pp-photos-16x2.pdf|PRINT SETTINGS.txt" {
		t.Fatalf("zip = %v", names)
	}
}

func TestPassportSizePhotoOrdersAreValidated(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	photo := upload(t, client, shop, photoFile("me.png"))
	doc := upload(t, client, shop, pdfFile("a.pdf", 1))

	client.PostJSON("/s/"+shop.Slug+"/orders", ppBody(photo.ID, 10, 1)).AssertUnprocessable().AssertInvalid("pp_photo.per_sheet")
	client.PostJSON("/s/"+shop.Slug+"/orders", ppBody(photo.ID, 8, 0)).AssertUnprocessable().AssertInvalid("pp_photo.sheets")
	client.PostJSON("/s/"+shop.Slug+"/orders", ppBody(photo.ID, 8, 11)).AssertUnprocessable().AssertInvalid("pp_photo.sheets")
	client.PostJSON("/s/"+shop.Slug+"/orders", ppBody(doc.ID, 8, 1)).AssertUnprocessable()

	// A shop that doesn't offer them refuses them.
	if _, err := model.Query[models.Shop]().WhereEq("id", shop.ID).Update(client.Context(), db.Values{"pp_set_paisa": nil}); err != nil {
		t.Fatal(err)
	}
	client.PostJSON("/s/"+shop.Slug+"/orders", ppBody(photo.ID, 8, 1)).AssertUnprocessable().AssertInvalid("pp_photo")
	client.AssertDatabaseEmpty("orders")
}

func TestTheOrderPageOffersFilesPhotosAndHours(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	client.Get("/s/"+shop.Slug).
		AssertOK().
		AssertProp("pp_photos.per_sheet", []any{float64(8), float64(16)}).
		AssertProp("shop.pp_set_paisa", float64(15000)).
		AssertProp("shop_hours.status.configured", false)
}

func TestTheContentSecurityPolicyLetsThePDFThumbnailWorkerRun(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	res := client.Get("/s/" + shop.Slug).AssertOK()
	csp := res.Header.Get("Content-Security-Policy")
	// pdf.js runs in a module worker served from /build (same origin), with
	// no eval and no WebAssembly, and draws into blob: image URLs.
	for _, want := range []string{"worker-src 'self'", "img-src 'self' data: blob:", "connect-src 'self'"} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP %q lacks %q", csp, want)
		}
	}
	for _, unwanted := range []string{"unsafe-eval", "wasm-unsafe-eval", "worker-src 'self' blob:", "worker-src *"} {
		if strings.Contains(csp, unwanted) {
			t.Errorf("CSP %q allows %q", csp, unwanted)
		}
	}
}

func TestPruningAlsoDeletesTheConvertedPDF(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	doc := upload(t, client, shop, pdfFile("a.pdf", 1))
	stored := storedUpload(t, client, doc.ID)
	converted := "uploads/converted-" + doc.ID.String() + ".pdf"
	if err := client.Disk("local").Put(client.Context(), converted, pdf(1)); err != nil {
		t.Fatal(err)
	}
	setUploadStatus(t, client, doc.ID, db.Values{"pdf_path": converted})

	client.Travel(25 * time.Hour)
	if result := prune(t, client); result.OrphansDeleted != 1 || result.Failed != 0 {
		t.Fatalf("result = %+v", result)
	}
	client.Disk("local").AssertMissing(stored.Path).AssertMissing(converted)
}

func zipText(t *testing.T, body, name string) string {
	t.Helper()

	archive, err := zip.NewReader(bytes.NewReader([]byte(body)), int64(len(body)))
	if err != nil {
		t.Fatalf("read zip: %v", err)
	}
	for _, file := range archive.File {
		if file.Name != name {
			continue
		}
		f, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(f)
		_ = f.Close()
		if err != nil {
			t.Fatal(err)
		}

		return string(data)
	}
	t.Fatalf("%s isn't in the zip", name)

	return ""
}
