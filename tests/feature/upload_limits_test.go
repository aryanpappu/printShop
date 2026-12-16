package feature_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math/rand/v2"
	"strings"
	"testing"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/handlers/uploads"
	"app/models"
	"app/routes"
	"app/tests"
)

func uploadsPath(shop models.Shop) string {
	return "/api/shops/" + shop.Slug + "/uploads"
}

// noisyPhoto is a PNG of random pixels, which doesn't compress: about
// width × height × 3 bytes.
func noisyPhoto(name string, width, height int) webtest.File {
	random := rand.New(rand.NewPCG(uint64(width), uint64(height)))
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			img.Set(x, y, color.RGBA{uint8(random.IntN(256)), uint8(random.IntN(256)), uint8(random.IntN(256)), 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}

	return webtest.File{Field: "file", Name: name, Content: buf.Bytes()}
}

// B1: a very long file name is cut to fit its column, keeping the
// extension, instead of failing with a server error after the file is
// stored.
func TestALongFileNameIsShortenedNotRefused(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	long := strings.Repeat("ठ", 300) + ".pdf"

	up := upload(t, client, shop, pdfFile(long, 1))

	stored, err := model.Find[models.Upload](client.Context(), up.ID)
	if err != nil {
		t.Fatal(err)
	}
	if utf8.RuneCountInString(stored.OriginalName) != uploads.MaxNameLength || !strings.HasSuffix(stored.OriginalName, ".pdf") {
		t.Errorf("stored name has %d characters (%q...)", utf8.RuneCountInString(stored.OriginalName), stored.OriginalName[:12])
	}
}

func TestFileNamesLoseControlCharactersAndPaths(t *testing.T) {
	cases := map[string]string{
		"report.pdf":            "report.pdf",
		"../../etc/passwd.pdf":  "....etcpasswd.pdf",
		"re\x00po\nrt.pdf":      "report.pdf",
		"  \t ":                 "file",
		"C:\\Users\\me\\cv.pdf": "C:Usersmecv.pdf",
	}
	for name, want := range cases {
		if got := uploads.CleanName(name); got != want {
			t.Errorf("CleanName(%q) = %q, want %q", name, got, want)
		}
	}
}

// T2: the 25 MB limit answers 422, and a body past the route's limit 413.
func TestUploadsOverTheSizeLimitAreRefused(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	tooBig := webtest.File{Field: "file", Name: "big.pdf", Content: append(pdf(1), bytes.Repeat([]byte{' '}, 25<<20)...)}
	client.WithHeader("Accept", "application/json").Upload(uploadsPath(shop), nil, tooBig).
		AssertUnprocessable().AssertInvalid("file")

	wayTooBig := webtest.File{Field: "file", Name: "huge.pdf", Content: bytes.Repeat([]byte{' '}, 27<<20)}
	client.WithHeader("Accept", "application/json").Upload(uploadsPath(shop), nil, wayTooBig).
		AssertStatus(413)

	client.AssertDatabaseEmpty("uploads")
}

func TestPDFsWithTooManyPagesAreRefused(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	client.WithHeader("Accept", "application/json").Upload(uploadsPath(shop), nil, pdfFile("phonebook.pdf", 2001)).
		AssertUnprocessable().AssertInvalid("file")
	client.AssertDatabaseEmpty("uploads")
}

// S1: a PDF built to exhaust the parser is refused before it's parsed.
func TestPDFsWithTooManyObjectsAreRefused(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	bomb := []byte("%PDF-1.5\n1 0 obj\n<< /Type /ObjStm /N 900000 /First 10 >>\nendobj\ntrailer\n<< /Size 900001 >>\n%%EOF\n")

	client.WithHeader("Accept", "application/json").
		Upload(uploadsPath(shop), nil, webtest.File{Field: "file", Name: "bomb.pdf", Content: bomb}).
		AssertUnprocessable().AssertInvalid("file")
	client.AssertDatabaseEmpty("uploads")
}

// S6: uploads are limited per minute, per day per address, per day per
// shop, and refused while the disk is nearly full.
func TestUploadsAreRateLimited(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	for range routes.UploadsPerMinute {
		client.WithHeader("Accept", "application/json").PostJSON(uploadsPath(shop), map[string]any{}).AssertUnprocessable()
	}
	client.WithHeader("Accept", "application/json").PostJSON(uploadsPath(shop), map[string]any{}).AssertTooManyRequests()
}

func TestAnAddressHasADailyUploadQuota(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{"UPLOAD_IP_DAILY_MB": "1"}))
	shop := openShop(t, client)
	photo := noisyPhoto("a.png", 400, 300) // about 360 KB

	upload(t, client, shop, photo)
	upload(t, client, shop, photo)
	client.WithHeader("Accept", "application/json").Upload(uploadsPath(shop), nil, photo).
		AssertUnprocessable().AssertInvalidMessage("file", "Too many files have been sent today")
	client.AssertDatabaseCount("uploads", 2)

	// Another address still can.
	client.WithIP("198.51.100.20").WithHeader("Accept", "application/json").
		Upload(uploadsPath(shop), nil, photo).AssertCreated()
}

func TestAShopHasADailyUploadQuota(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{"UPLOAD_SHOP_DAILY_MB": "1"}))
	shop := openShop(t, client)
	other := openShop(t, client)
	photo := noisyPhoto("a.png", 400, 300)

	upload(t, client, shop, photo)
	client.WithIP("198.51.100.21").WithHeader("Accept", "application/json").Upload(uploadsPath(shop), nil, photo).AssertCreated()
	client.WithIP("198.51.100.22").WithHeader("Accept", "application/json").Upload(uploadsPath(shop), nil, photo).
		AssertUnprocessable().AssertInvalid("file")

	// Other shops aren't affected.
	upload(t, client, other, photo)
}

func TestARefusedUploadDoesntUseUpTheQuota(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{"UPLOAD_IP_DAILY_MB": "1"}))
	shop := openShop(t, client)
	broken := webtest.File{Field: "file", Name: "broken.pdf", Content: append([]byte("%PDF-1.4\nnot a pdf"), bytes.Repeat([]byte{' '}, 600<<10)...)}

	for range 3 {
		client.WithHeader("Accept", "application/json").Upload(uploadsPath(shop), nil, broken).AssertUnprocessable()
	}
	upload(t, client, shop, noisyPhoto("a.png", 400, 300))
}

func TestUploadsWaitWhenTheDiskIsNearlyFull(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{"UPLOAD_MIN_FREE_MB": "1000000000"}))
	shop := openShop(t, client)

	client.WithHeader("Accept", "application/json").Upload(uploadsPath(shop), nil, pdfFile("a.pdf", 1)).
		AssertStatus(503).
		AssertHeader("Retry-After", "10").
		AssertJSONPath("errors.file.0", "The shop can't take more files right now. Please try again later or bring the file to the counter.")
	client.AssertDatabaseEmpty("uploads")
}

// S6: other websites can't make their visitors' browsers upload here.
func TestCrossSiteUploadsAreRefused(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	client.WithHeader("Accept", "application/json").WithHeader("Origin", "https://evil.example").
		Upload(uploadsPath(shop), nil, pdfFile("a.pdf", 1)).AssertForbidden()
	client.WithHeader("Accept", "application/json").WithHeader("Sec-Fetch-Site", "cross-site").
		Upload(uploadsPath(shop), nil, pdfFile("a.pdf", 1)).AssertForbidden()
	client.AssertDatabaseEmpty("uploads")

	// The order page's own requests are same-origin.
	client.WithHeader("Accept", "application/json").WithHeader("Sec-Fetch-Site", "same-origin").
		Upload(uploadsPath(shop), nil, pdfFile("a.pdf", 1)).AssertCreated()
	client.AssertDatabaseHas("uploads", db.Values{"shop_id": shop.ID})
}

// The counter sends every walk-in's files from one address, so staff uploads
// count only against the shop's quota.
func TestStaffUploadsDontUseUpTheCountersAddressQuota(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{"UPLOAD_IP_DAILY_MB": "1"}))
	shop := openShop(t, client)
	staff := staffOf(client, shop)
	photo := noisyPhoto("a.png", 400, 300) // about 360 KB

	for range 4 {
		client.ActingAs(&staff).WithHeader("Accept", "application/json").
			Upload("/staff/uploads", nil, photo).AssertCreated()
	}

	// Customers from the same address still have their whole quota.
	upload(t, client, shop, photo)
	upload(t, client, shop, photo)
}

func TestStaffUploadsCountAgainstTheShopsQuota(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{"UPLOAD_SHOP_DAILY_MB": "1"}))
	shop := openShop(t, client)
	staff := staffOf(client, shop)
	photo := noisyPhoto("a.png", 400, 300)

	for range 2 {
		client.ActingAs(&staff).WithHeader("Accept", "application/json").
			Upload("/staff/uploads", nil, photo).AssertCreated()
	}
	client.ActingAs(&staff).WithHeader("Accept", "application/json").
		Upload("/staff/uploads", nil, photo).
		AssertUnprocessable().AssertInvalidMessage("file", "Too many files have been sent today")
}
