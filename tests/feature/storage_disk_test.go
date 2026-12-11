package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
)

// With FILESYSTEM_DISK=s3, uploads go to the S3 disk (faked here) and
// nothing is written to the local disk.
func TestUploadsGoToTheConfiguredDisk(t *testing.T) {
	client := newClientWith(t,
		laraveltest.Env(map[string]string{
			"FILESYSTEM_DISK":       "s3",
			"AWS_BUCKET":            "chhapo-test",
			"AWS_DEFAULT_REGION":    "us-east-1",
			"AWS_ACCESS_KEY_ID":     "test",
			"AWS_SECRET_ACCESS_KEY": "test",
		}),
		laraveltest.FakeDisk("s3"),
	)
	shop := openShop(t, client)

	up := upload(t, client, shop, pdfFile("notes.pdf", 2))
	stored := storedUpload(t, client, up.ID)

	client.Disk("s3").AssertExists(stored.Path)
	client.Disk("local").AssertMissing(stored.Path)

	order := placeOrder(t, client, shop, pdfFile("more.pdf", 1))
	staff := staffOf(client, shop)
	client.ActingAs(&staff).Get("/staff/orders/" + order.ID.String() + "/files.zip").AssertOK()
}
