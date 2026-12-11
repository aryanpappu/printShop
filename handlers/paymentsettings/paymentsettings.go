// Package paymentsettings is the owner's part of Settings for payments and
// receipts: the shop's own Fonepay/bank QR image, which online wallets it
// offers, and the PAN/VAT details printed on its bills.
package paymentsettings

import (
	"context"
	"fmt"
	"image"
	_ "image/jpeg" // QR images may be JPEG,
	_ "image/png"  // PNG
	"log/slog"
	"os"
	"strings"

	_ "golang.org/x/image/webp" // or WebP.

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
	"app/support/files"
)

// MaxQRKilobytes is the largest QR image an owner may upload.
const MaxQRKilobytes = 2048

// MaxQRPixels is the longest side a QR image may have.
const MaxQRPixels = 4000

// Settings is what the Settings page shows for payments and receipts.
type Settings struct {
	PanNumber     string `json:"pan_number"`
	VatRegistered bool   `json:"vat_registered"`
	HasQR         bool   `json:"has_qr"`
	QRURL         string `json:"qr_url"`
	EsewaEnabled  bool   `json:"esewa_enabled"`
	KhaltiEnabled bool   `json:"khalti_enabled"`
	// EsewaAvailable and KhaltiAvailable say whether the platform has the
	// wallet's merchant keys; without them the shop's switch does nothing.
	EsewaAvailable  bool `json:"esewa_available"`
	KhaltiAvailable bool `json:"khalti_available"`
	// Sandbox is true when a wallet that is set up uses test values, so the
	// page can say no real money moves.
	Sandbox bool `json:"sandbox"`
}

// Props is the Settings page's payment_settings prop, loaded when the page
// renders:
//
//	"payment_settings": paymentsettings.Props(shop.ID),
func Props(shopID int64) func(context.Context) (Settings, error) {
	return func(ctx context.Context) (Settings, error) {
		saved, err := actions.PaymentSettings(ctx, shopID)
		if err != nil {
			return Settings{}, err
		}
		cfg := services.From(ctx).Payments

		settings := Settings{
			PanNumber:       saved.PanNumber,
			VatRegistered:   saved.VatRegistered,
			HasQR:           saved.HasQR(),
			EsewaEnabled:    saved.EsewaEnabled,
			KhaltiEnabled:   saved.KhaltiEnabled,
			EsewaAvailable:  cfg.Esewa.Ready() && actions.CheckLiveSetup(cfg, models.Esewa) == nil,
			KhaltiAvailable: cfg.Khalti.Ready() && actions.CheckLiveSetup(cfg, models.Khalti) == nil,
			Sandbox:         (cfg.Esewa.Ready() && cfg.Esewa.UsesSandbox()) || (cfg.Khalti.Ready() && cfg.Khalti.UsesSandbox()),
		}
		if settings.HasQR {
			settings.QRURL, err = urls.Route(ctx, "paymentsettings.qr")
			if err != nil {
				return Settings{}, err
			}
		}

		return settings, nil
	}
}

type PaymentsForm struct {
	EsewaEnabled  bool `json:"esewa_enabled"`
	KhaltiEnabled bool `json:"khalti_enabled"`
}

func (f *PaymentsForm) Rules() validation.Rules {
	return validation.For(f)
}

// Update switches the shop's online wallets on or off.
func Update(r *web.Request) *web.Response {
	shop, err := ownShop(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PaymentsForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.SavePaymentSettings(r, shop.ID, db.Values{
		"esewa_enabled":  form.EsewaEnabled,
		"khalti_enabled": form.KhaltiEnabled,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Payment settings saved.")

	return web.Back()
}

type ReceiptsForm struct {
	PanNumber     string `json:"pan_number"`
	VatRegistered bool   `json:"vat_registered"`
}

func (f *ReceiptsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PanNumber, rule.Regex(`^[0-9]{9}$`).Message("A PAN or VAT number has 9 digits.")).Label("PAN/VAT number"),
	)
}

// UpdateReceipts saves what the shop's bills show.
func UpdateReceipts(r *web.Request) *web.Response {
	shop, err := ownShop(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ReceiptsForm]()
	if err != nil {
		return web.Fail(err)
	}
	pan := strings.TrimSpace(form.PanNumber)
	if form.VatRegistered && pan == "" {
		return web.Invalid("pan_number", "Enter the shop's VAT number to show VAT on bills.")
	}

	err = actions.SavePaymentSettings(r, shop.ID, db.Values{
		"pan_number":     pan,
		"vat_registered": form.VatRegistered,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Receipt details saved.")

	return web.Back()
}

type QRForm struct {
	QR *web.Upload `json:"qr"`
}

func (f *QRForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.QR, rule.Required, rule.Mimes("jpg", "png", "webp"), rule.Max(MaxQRKilobytes)).Label("QR image"),
	)
}

// StoreQR keeps the shop's own Fonepay/bank QR image on the private
// disk, replacing any earlier one.
func StoreQR(r *web.Request) *web.Response {
	shop, err := ownShop(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[QRForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := checkImage(form.QR.Path()); err != nil {
		return web.Invalid("qr", "We couldn't read this image. Upload a clear photo or screenshot of the QR as JPG, PNG or WebP.")
	}

	old, err := actions.PaymentSettings(r, shop.ID)
	if err != nil {
		return web.Fail(err)
	}

	disk := files.Disk(r)
	path, err := form.QR.Store(r, disk, fmt.Sprintf("shop-qr/%d", shop.ID))
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.SavePaymentSettings(r, shop.ID, db.Values{"qr_path": path, "qr_content_type": form.QR.ContentType()}); err != nil {
		if deleteErr := disk.Delete(r, path); deleteErr != nil {
			slog.WarnContext(r, "Couldn't delete a QR image that failed to save.", "shop", shop.ID, "error", deleteErr)
		}

		return web.Fail(err)
	}
	if old.HasQR() && *old.QRPath != path {
		if err := disk.Delete(r, *old.QRPath); err != nil {
			slog.WarnContext(r, "Couldn't delete the shop's old QR image.", "shop", shop.ID, "error", err)
		}
	}

	inertia.Flash(r, "toast", "Payment QR saved. Customers now see it on their order page.")

	return web.Back()
}

// DestroyQR removes the shop's QR, so customers pay at the counter.
func DestroyQR(r *web.Request) *web.Response {
	shop, err := ownShop(r)
	if err != nil {
		return web.Fail(err)
	}

	old, err := actions.PaymentSettings(r, shop.ID)
	if err != nil {
		return web.Fail(err)
	}
	if old.HasQR() {
		if err := actions.SavePaymentSettings(r, shop.ID, db.Values{"qr_path": nil, "qr_content_type": ""}); err != nil {
			return web.Fail(err)
		}
		if err := files.Disk(r).Delete(r, *old.QRPath); err != nil {
			slog.WarnContext(r, "Couldn't delete the shop's QR image.", "shop", shop.ID, "error", err)
		}
	}

	inertia.Flash(r, "toast", "Payment QR removed.")

	return web.Back()
}

// checkImage decodes an image's header and checks its size, so only a real
// picture of sensible size is kept.
func checkImage(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	config, _, err := image.DecodeConfig(file)
	if err != nil {
		return err
	}
	if config.Width < 50 || config.Height < 50 || config.Width > MaxQRPixels || config.Height > MaxQRPixels {
		return fmt.Errorf("image is %d×%d", config.Width, config.Height)
	}

	return nil
}

func ownShop(r *web.Request) (models.Shop, error) {
	return models.StaffShop(r, models.ManageShopSettings)
}
