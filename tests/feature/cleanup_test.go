package feature_test

import (
	"strconv"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/commands"
	"app/models"
	"app/tests"
)

// newClientWith is newClient with extra options, such as environment
// variables.
func newClientWith(t *testing.T, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	return tests.New(t, append([]laraveltest.Option{laraveltest.FakeDisk("local")}, with...)...)
}

// storedUpload loads an upload's row, path included.
func storedUpload(t *testing.T, client *laraveltest.Client, id uuid.UUID) models.Upload {
	t.Helper()

	up, err := model.Query[models.Upload]().WhereEq("id", id).First(client.Context())
	if err != nil {
		t.Fatalf("load upload %s: %v", id, err)
	}

	return up
}

// finishOrder moves an order straight to status, as of the client's clock.
func finishOrder(t *testing.T, client *laraveltest.Client, order models.Order, status models.OrderStatus) {
	t.Helper()

	if _, err := model.Query[models.Order]().WhereEq("id", order.ID).Update(client.Context(), db.Values{"status": status}); err != nil {
		t.Fatalf("finish order: %v", err)
	}
}

func prune(t *testing.T, client *laraveltest.Client) commands.PruneResult {
	t.Helper()

	result, err := commands.PruneUploads(client.Context())
	if err != nil {
		t.Fatalf("prune uploads: %v", err)
	}

	return result
}

func TestPruningDeletesUploadsNeverPutOnAnOrderAfterADay(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	abandoned := storedUpload(t, client, upload(t, client, shop, pdfFile("abandoned.pdf", 1)).ID)
	client.Disk("local").AssertExists(abandoned.Path)

	client.Travel(25 * time.Hour)
	fresh := storedUpload(t, client, upload(t, client, shop, photoFile("fresh.png")).ID)

	result := prune(t, client)

	if result.OrphansDeleted != 1 || result.FilesPurged != 0 || result.Failed != 0 {
		t.Errorf("result = %+v, want one orphan deleted", result)
	}
	client.AssertDatabaseMissing("uploads", db.Values{"id": abandoned.ID})
	client.Disk("local").AssertMissing(abandoned.Path)

	client.AssertDatabaseHas("uploads", db.Values{"id": fresh.ID})
	client.Disk("local").AssertExists(fresh.Path)
}

func TestPruningKeepsUploadsThatAreOnAnOrder(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	order := placeOrder(t, client, shop, pdfFile("open.pdf", 1))
	up := storedUpload(t, client, order.Items[0].UploadID)

	client.Travel(30 * 24 * time.Hour)
	prune(t, client)

	// The order is still open, so its file stays however old it is.
	client.AssertDatabaseHas("uploads", db.Values{"id": up.ID, "purged_at": nil})
	client.Disk("local").AssertExists(up.Path)
}

func TestPruningPurgesTheFilesOfOrdersFinishedMoreThanAWeekAgo(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	collected := placeOrder(t, client, shop, pdfFile("collected.pdf", 1))
	cancelled := placeOrder(t, client, shop, pdfFile("cancelled.pdf", 1))
	ready := placeOrder(t, client, shop, pdfFile("ready.pdf", 1))
	finishOrder(t, client, collected, models.Collected)
	finishOrder(t, client, cancelled, models.Cancelled)
	finishOrder(t, client, ready, models.Ready)

	client.Travel(5 * 24 * time.Hour)
	recent := placeOrder(t, client, shop, pdfFile("recent.pdf", 1))
	finishOrder(t, client, recent, models.Collected)

	client.Travel(3 * 24 * time.Hour)
	result := prune(t, client)

	if result.FilesPurged != 2 || result.OrphansDeleted != 0 || result.Failed != 0 {
		t.Errorf("result = %+v, want two files purged", result)
	}

	for _, order := range []models.Order{collected, cancelled} {
		up := storedUpload(t, client, order.Items[0].UploadID)
		if up.PurgedAt == nil {
			t.Errorf("upload %s of a %s order wasn't marked purged", up.ID, order.Code)
		}
		client.Disk("local").AssertMissing(up.Path)
		// The order and its line keep the shop's history.
		client.AssertDatabaseHas("orders", db.Values{"id": order.ID})
		client.AssertDatabaseHas("order_items", db.Values{"id": order.Items[0].ID, "upload_id": up.ID})
	}

	for _, order := range []models.Order{ready, recent} {
		up := storedUpload(t, client, order.Items[0].UploadID)
		if up.PurgedAt != nil {
			t.Errorf("upload %s was purged too early", up.ID)
		}
		client.Disk("local").AssertExists(up.Path)
	}

	// A second run finds nothing left to do.
	if again := prune(t, client); again != (commands.PruneResult{}) {
		t.Errorf("second run = %+v, want nothing", again)
	}
}

func TestTheRetentionPeriodComesFromTheEnvironment(t *testing.T) {
	client := newClientWith(t, laraveltest.Env(map[string]string{"UPLOAD_RETENTION_DAYS": "2"}))
	shop := openShop(t, client)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	finishOrder(t, client, order, models.Collected)

	client.Travel(3 * 24 * time.Hour)
	if result := prune(t, client); result.FilesPurged != 1 {
		t.Errorf("result = %+v, want the file purged after 2 days", result)
	}
}

func TestARetentionOfZeroDaysKeepsFinishedOrdersFiles(t *testing.T) {
	client := newClientWith(t, laraveltest.Env(map[string]string{"UPLOAD_RETENTION_DAYS": "0"}))
	shop := openShop(t, client)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	finishOrder(t, client, order, models.Collected)

	client.Travel(365 * 24 * time.Hour)
	if result := prune(t, client); result.FilesPurged != 0 {
		t.Errorf("result = %+v, want nothing purged", result)
	}
}

func TestAPurgedFileCantBeDownloaded(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("thesis.pdf", 2))
	path := "/staff/orders/" + order.ID.String() + "/files/" + strconv.FormatInt(order.Items[0].ID, 10)

	client.ActingAs(&user).Get(path).AssertOK().AssertDownload("thesis.pdf")

	finishOrder(t, client, order, models.Collected)
	client.Travel(8 * 24 * time.Hour)
	prune(t, client)

	client.ActingAs(&user).Get(path).
		AssertGone().
		AssertInertia("Error").
		AssertProp("error.status", 410)
	client.ActingAs(&user).WithHeader("Accept", "application/json").Get(path).AssertGone()
}

func TestThePruneCommandRunsTheRetentionJob(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	up := storedUpload(t, client, upload(t, client, shop, pdfFile("abandoned.pdf", 1)).ID)

	client.Travel(2 * 24 * time.Hour)
	client.Command("uploads:prune").AssertSuccessful()

	client.AssertDatabaseMissing("uploads", db.Values{"id": up.ID})
	client.Disk("local").AssertMissing(up.Path)
}
