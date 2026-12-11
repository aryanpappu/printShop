package feature_test

import (
	"bytes"
	"image/png"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/webtest"
)

func TestTheWebAppManifestStartsOnTheStaffQueue(t *testing.T) {
	client := newClient(t)

	client.Get("/manifest.webmanifest").AssertOK().
		AssertHeaderContains("Content-Type", "application/manifest+json").
		AssertJSONMatches(func(manifest *webtest.JSON) {
			manifest.Equals("start_url", "/staff").
				Equals("id", "/staff").
				Equals("scope", "/").
				Equals("display", "standalone").
				Equals("theme_color", "#17595d").
				Count("icons", 2).
				Equals("icons.0.src", "/icons/icon-192.png").
				Equals("icons.1.sizes", "512x512").
				Etc()
		})
}

func TestAppIconsArePNGsOfTheirSize(t *testing.T) {
	client := newClient(t)

	for _, size := range []int{192, 512} {
		res := client.Get("/icons/icon-"+strconv.Itoa(size)+".png").AssertOK().AssertHeader("Content-Type", "image/png")
		img, err := png.Decode(bytes.NewReader([]byte(res.Body)))
		if err != nil {
			t.Fatal(err)
		}
		if b := img.Bounds(); b.Dx() != size || b.Dy() != size {
			t.Fatalf("icon %d is %v", size, b)
		}
	}

	client.Get("/icons/icon-64.png").AssertNotFound()
	client.Get("/icons/logo.png").AssertNotFound()
}

func TestTheServiceWorkerNeverCachesOrdersOrUploads(t *testing.T) {
	client := newClient(t)

	res := client.Get("/sw.js").AssertOK().
		AssertHeaderContains("Content-Type", "javascript").
		AssertHeader("Service-Worker-Allowed", "/").
		AssertHeader("Cache-Control", "no-cache").
		AssertSee("/build/assets/").
		AssertSee("'/offline'").
		AssertDontSee("__VERSION__").
		AssertDontSee("__PRECACHE__")

	// The only things put in a cache are the precached build, the offline
	// page and its icon, and responses under /build/assets/.
	if strings.Contains(res.Body, "/orders") || strings.Contains(res.Body, "/uploads") {
		t.Fatal("the service worker mentions order or upload paths")
	}
}

func TestTheOfflinePageStandsAlone(t *testing.T) {
	client := newClient(t)

	client.Get("/offline").AssertOK().
		AssertSee("No internet connection").
		AssertHeaderContains("Content-Security-Policy", "default-src 'none'").
		AssertDontSee("<script")
}

func TestPagesAllowTheServiceWorkerAndManifest(t *testing.T) {
	client := newClient(t)

	client.Get("/login").AssertOK().
		AssertHeaderContains("Content-Security-Policy", "worker-src 'self'").
		AssertHeaderContains("Content-Security-Policy", "manifest-src 'self'")
}
