package routes

import (
	"go.laravel.com/routing"

	"app/handlers/pwa"
)

// pwa registers the installable staff app's files: the manifest, icons,
// offline page and service worker. They hold nothing about any shop, so
// they go outside the session stack.
func pwaRoutes(route *routing.Router) {
	route.Get("/manifest.webmanifest", pwa.Manifest).Name("pwa.manifest")
	route.Get("/icons/{icon}", pwa.Icon).Where("icon", routing.Matches(`icon-[0-9]+\.png`)).Name("pwa.icon")
	route.Get("/sw.js", pwa.ServiceWorker).Name("pwa.worker")
	route.Get(pwa.OfflinePath, pwa.Offline).Name("pwa.offline")
}
