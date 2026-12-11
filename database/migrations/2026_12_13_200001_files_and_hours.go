package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addConversionToUploadsTable lets a Word or PowerPoint file be stored as
// the customer sent it while the queue worker converts it to PDF: status is
// converting until the PDF is stored at pdf_path (ready) or the conversion
// fails (failed, with a short reason the order page shows). Every upload
// stored so far was a PDF or a photo, so it is ready.
func addConversionToUploadsTable(ctx context.Context) error {
	return schema.Alter(ctx, "uploads", func(table *schema.Blueprint) {
		table.Enum("status", "ready", "converting", "failed").Default("ready")
		table.String("pdf_path").Nullable()
		table.String("failure").Nullable()
	})
}

// addPageRangesToOrderItems keeps the pages a customer asked for ("1-5, 8")
// on each file of an order, null meaning every page. page_count stays the
// number of pages printed (and priced). It also adds the passport-size photo
// sheet: an item of kind pp_photo prints its one photo photos_per_sheet times
// (8 or 16) on each of copies sheets.
func addPageRangesToOrderItems(ctx context.Context) error {
	return schema.Alter(ctx, "order_items", func(table *schema.Blueprint) {
		table.String("page_range").Length(200).Nullable()
		table.Integer("photos_per_sheet").Nullable()
		table.Enum("kind", "document", "collage_photo", "pp_photo").Change()
		table.Check("order_items_photos_per_sheet_check", "photos_per_sheet is null or photos_per_sheet in (8, 16)")
	})
}

// createShopHoursTables holds each shop's weekly opening hours (one row per
// open weekday, 0 = Sunday, in minutes after midnight Nepal time; a weekday
// without a row is a closed day) and its dated closures, such as Dashain.
// Shops also get an optional map link and the price of a set of eight
// passport-size photos (null: not offered), Rs 150 to start with, as the
// default service catalogue charges.
func createShopHoursTables(ctx context.Context) error {
	err := schema.Create(ctx, "shop_hours", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("shop_id").Constrained().CascadeOnDelete()
		table.SmallInteger("weekday")
		table.Integer("opens_minute")
		table.Integer("closes_minute")
		table.Timestamps()

		table.Unique("shop_id", "weekday")
		table.Check("shop_hours_weekday_check", "weekday between 0 and 6")
		table.Check("shop_hours_minutes_check", "opens_minute >= 0 and closes_minute <= 1440 and opens_minute < closes_minute")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "shop_closures", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("shop_id").Constrained().CascadeOnDelete()
		table.Date("starts_on")
		table.Date("ends_on")
		table.String("note").Length(100).Default("")
		table.Timestamps()

		table.Index("shop_id", "ends_on")
		table.Check("shop_closures_dates_check", "starts_on <= ends_on")
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "shops", func(table *schema.Blueprint) {
		table.String("map_url").Length(500).Nullable()
		table.BigInteger("pp_set_paisa").Nullable().Default(15000)
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, "alter table shops add constraint shops_pp_set_paisa_check check (pp_set_paisa is null or (pp_set_paisa >= 0 and pp_set_paisa <= 1000000))")

	return err
}
