package seeders

import (
	"cmp"
	"context"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

// database opens a demo shop and its owner, and adds the platform admin when
// SEED_ADMIN_EMAIL and SEED_ADMIN_PASSWORD are set. It's safe to run again: a
// shop or account that already exists is left as it is.
func database(ctx context.Context) error {
	shop, err := model.Query[models.Shop]().WhereEq("slug", "demo").First(ctx)
	if db.IsNotFound(err) {
		shop = models.Shop{Slug: "demo", Name: "Chhapo Demo Print Shop", Address: "New Road, Kathmandu", Phone: "01-5555555"}
		err = actions.OpenShop(ctx, &shop)
	}
	if err != nil {
		return err
	}

	password, err := hash.Make(ctx, cmp.Or(os.Getenv("SEED_OWNER_PASSWORD"), "password"))
	if err != nil {
		return err
	}

	_, _, err = model.FirstOrCreate[models.User](ctx,
		db.Values{"email": cmp.Or(os.Getenv("SEED_OWNER_EMAIL"), "owner@chhapo.test")},
		db.Values{"name": "Shop Owner", "password": password, "shop_id": shop.ID, "role": models.Owner},
	)
	if err != nil {
		return err
	}

	return admin(ctx)
}
