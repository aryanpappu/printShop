package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"
)

func TestUploadingAPDFReportsItsPageCount(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	res := client.WithHeader("Accept", "application/json").
		Upload("/api/shops/"+shop.Slug+"/uploads", nil, pdfFile("thesis.pdf", 3)).
		AssertCreated().
		AssertJSONPath("original_name", "thesis.pdf").
		AssertJSONPath("page_count", 3).
		AssertJSONPath("kind", "document").
		AssertJSONPath("shop_id", shop.ID).
		AssertJSONPath("order_id", nil).
		AssertJSONMissingPath("path")

	up := res.JSON[uploaded]()
	client.AssertDatabaseHas("uploads", db.Values{
		"id": up.ID, "shop_id": shop.ID, "page_count": 3, "kind": "document", "content_type": "application/pdf",
	})
}

func TestUploadingAPhotoCountsAsOnePage(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	client.WithHeader("Accept", "application/json").
		Upload("/api/shops/"+shop.Slug+"/uploads", nil, photoFile("passport.png")).
		AssertCreated().
		AssertJSONPath("original_name", "passport.png").
		AssertJSONPath("page_count", 1).
		AssertJSONPath("kind", "photo")
}

func TestUploadingAnUnsupportedFileTypeIsRejected(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	client.WithHeader("Accept", "application/json").
		Upload("/api/shops/"+shop.Slug+"/uploads", nil, webtest.File{Field: "file", Name: "notes.txt", Content: []byte("just some plain text, not a printable file\n")}).
		AssertUnprocessable().
		AssertInvalid("file")

	client.AssertDatabaseEmpty("uploads")
}

func TestAFileThatOnlyPretendsToBeAPDFIsRejected(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	client.WithHeader("Accept", "application/json").
		Upload("/api/shops/"+shop.Slug+"/uploads", nil, webtest.File{Field: "file", Name: "broken.pdf", Content: []byte("%PDF-1.4\nthis is not really a pdf\n")}).
		AssertUnprocessable().
		AssertInvalid("file")

	client.AssertDatabaseEmpty("uploads")
}

func TestAnUploadNeedsAFile(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	client.WithHeader("Accept", "application/json").
		Upload("/api/shops/"+shop.Slug+"/uploads", nil).
		AssertUnprocessable().
		AssertInvalid("file")
}

func TestAClosedShopRejectsUploads(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client, closed)

	client.WithHeader("Accept", "application/json").
		Upload("/api/shops/"+shop.Slug+"/uploads", nil, pdfFile("thesis.pdf", 1)).
		AssertUnprocessable().
		AssertInvalidMessage("file", "isn't taking online orders")

	client.AssertDatabaseEmpty("uploads")
}

func TestUploadingToAnUnknownShopIsNotFound(t *testing.T) {
	client := newClient(t)

	client.WithHeader("Accept", "application/json").
		Upload("/api/shops/no-such-shop/uploads", nil, pdfFile("thesis.pdf", 1)).
		AssertNotFound()
}
