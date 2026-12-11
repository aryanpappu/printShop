package orders

import (
	"net/url"

	"go.laravel.com/config"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/models"
)

// PublicURL is the address of a shop's order page as customers' phones reach
// it. It is built from APP_URL rather than the address staff happen to use,
// so a QR poster printed from localhost or a LAN address still works.
func PublicURL(r *web.Request, shop models.Shop) (string, error) {
	link, err := urls.Route(r, "orders.create", "shop", shop.Slug)
	if err != nil {
		return "", err
	}

	root, err := url.Parse(config.From(r).App.URL)
	if err != nil || root.Scheme == "" || root.Host == "" {
		return link, nil
	}

	parsed, err := url.Parse(link)
	if err != nil {
		return "", err
	}
	parsed.Scheme, parsed.Host = root.Scheme, root.Host

	return parsed.String(), nil
}
