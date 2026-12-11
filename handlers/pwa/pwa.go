// Package pwa makes the staff pages an installable app (a progressive web
// app): a web app manifest, icons drawn from the logo, an offline page and
// a service worker. The worker caches only the built JavaScript and CSS
// (their names change with every build) and the offline page. It never
// caches pages, order data, uploads or downloads, so nothing a customer
// sent stays on a phone. Orders entered while offline are a later step.
package pwa

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"go.laravel.com/config"
	"go.laravel.com/web"
)

// ThemeColor is the logo's teal, used for the browser's toolbar.
const ThemeColor = "#17595d"

// IconSizes are the PNG icons the manifest lists.
var IconSizes = []int{192, 512}

// Manifest is the web app manifest. The app starts on the print queue.
func Manifest(r *web.Request) *web.Response {
	name := config.From(r).App.Name
	if name == "" {
		name = "Chhapo"
	}

	icons := []map[string]string{}
	for _, size := range IconSizes {
		icons = append(icons, map[string]string{
			"src":     fmt.Sprintf("/icons/icon-%d.png", size),
			"sizes":   fmt.Sprintf("%dx%d", size, size),
			"type":    "image/png",
			"purpose": "any maskable",
		})
	}

	manifest := map[string]any{
		"id":               "/staff",
		"name":             name + " staff",
		"short_name":       name,
		"description":      "The print queue and counter for your shop.",
		"start_url":        "/staff",
		"scope":            "/",
		"display":          "standalone",
		"orientation":      "any",
		"background_color": "#fbf8f1",
		"theme_color":      ThemeColor,
		"icons":            icons,
	}

	data, err := json.Marshal(manifest)
	if err != nil {
		return web.Fail(err)
	}

	return body(data, "application/manifest+json").
		WithHeader("Cache-Control", "public, max-age=3600")
}

var icons sync.Map // size → []byte

// Icon serves a PNG app icon, drawn once per size.
func Icon(r *web.Request) *web.Response {
	size := 0
	switch r.PathValue("icon") {
	case "icon-192.png":
		size = 192
	case "icon-512.png":
		size = 512
	default:
		return web.Abort(http.StatusNotFound)
	}

	data, ok := icons.Load(size)
	if !ok {
		data, _ = icons.LoadOrStore(size, IconPNG(size))
	}

	return body(data.([]byte), "image/png").
		WithHeader("Cache-Control", "public, max-age=86400")
}

// OfflinePath is the page staff see when the shop's internet is down.
const OfflinePath = "/offline"

// Offline is the page the service worker shows for a staff page it can't
// reach. It has no scripts and loads nothing else.
func Offline(r *web.Request) *web.Response {
	name := config.From(r).App.Name
	if name == "" {
		name = "Chhapo"
	}

	return body([]byte(strings.ReplaceAll(offlineHTML, "{{name}}", htmlEscape(name))), "text/html; charset=utf-8").
		WithHeader("Cache-Control", "no-cache").
		WithHeader("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'self'")
}

// ServiceWorker serves the worker script. Its version follows the build, so
// a new build replaces the cached assets.
func ServiceWorker(r *web.Request) *web.Response {
	version, precache := buildAssets(config.From(r).App.BasePath)

	list, _ := json.Marshal(precache)
	script := strings.NewReplacer(
		"__VERSION__", version,
		"__PRECACHE__", string(list),
		"__OFFLINE__", OfflinePath,
	).Replace(serviceWorkerJS)

	return body([]byte(script), "text/javascript; charset=utf-8").
		WithHeader("Cache-Control", "no-cache").
		WithHeader("Service-Worker-Allowed", "/")
}

type viteChunk struct {
	File    string   `json:"file"`
	CSS     []string `json:"css"`
	Imports []string `json:"imports"`
	IsEntry bool     `json:"isEntry"`
}

// buildAssets reads Vite's manifest: a short hash of it as the cache
// version, and the files the app's entry needs, to cache on install.
// Without a build (during `npm run dev`) the version is "dev" and nothing
// is cached ahead.
func buildAssets(base string) (string, []string) {
	data, err := os.ReadFile(filepath.Join(base, "public", "build", "manifest.json"))
	if err != nil {
		return "dev", []string{}
	}

	sum := sha256.Sum256(data)
	version := hex.EncodeToString(sum[:])[:12]

	var manifest map[string]viteChunk
	if err := json.Unmarshal(data, &manifest); err != nil {
		return version, []string{}
	}

	files := []string{}
	seen := map[string]bool{}
	var add func(key string)
	add = func(key string) {
		chunk, ok := manifest[key]
		if !ok || seen[key] {
			return
		}
		seen[key] = true
		for _, f := range append([]string{chunk.File}, chunk.CSS...) {
			if f != "" && !slices.Contains(files, "/build/"+f) {
				files = append(files, "/build/"+f)
			}
		}
		for _, imported := range chunk.Imports {
			add(imported)
		}
	}
	add("resources/js/app.tsx")

	return version, files
}

// body is a 200 OK response with the given bytes and content type.
func body(data []byte, contentType string) *web.Response {
	return &web.Response{
		Status: http.StatusOK,
		Header: http.Header{"Content-Type": {contentType}, "X-Content-Type-Options": {"nosniff"}},
		Body:   data,
	}
}

func htmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;").Replace(s)
}

const offlineHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="theme-color" content="#17595d">
<title>Offline · {{name}}</title>
<style>
body{margin:0;min-height:100vh;display:grid;place-items:center;background:#fbf8f1;color:#1c1917;font:16px/1.5 system-ui,-apple-system,"Segoe UI",Roboto,sans-serif}
main{max-width:360px;margin:24px;padding:32px 28px;background:#fff;border-radius:16px;box-shadow:0 1px 3px rgba(0,0,0,.08);text-align:center}
img{width:72px;height:72px;border-radius:16px}
h1{font-size:1.3rem;margin:16px 0 8px;color:#12464a}
p{margin:0 0 20px;color:#57534e}
a{display:inline-block;padding:10px 22px;border-radius:999px;background:#17595d;color:#fff;text-decoration:none;font-weight:600}
</style>
</head>
<body>
<main>
<img src="/icons/icon-192.png" alt="">
<h1>No internet connection</h1>
<p>{{name}} can't reach the shop's server right now. Orders already in the queue are safe. Take walk-in jobs on paper and enter them when the connection is back.</p>
<a href="/staff">Try again</a>
</main>
</body>
</html>
`

const serviceWorkerJS = `// Chhapo's service worker. It caches only the built assets and the offline
// page; pages, order data, uploads and downloads always come from the
// network and are never stored.
const VERSION = '__VERSION__';
const ASSETS = 'chhapo-assets-' + VERSION;
const PAGES = 'chhapo-offline-' + VERSION;
const OFFLINE_URL = '__OFFLINE__';
const PRECACHE = __PRECACHE__;

self.addEventListener('install', (event) => {
    event.waitUntil(
        (async () => {
            const pages = await caches.open(PAGES);
            await pages.addAll([new Request(OFFLINE_URL, { cache: 'reload' }), '/icons/icon-192.png']);
            const assets = await caches.open(ASSETS);
            await assets.addAll(PRECACHE).catch(() => undefined);
            await self.skipWaiting();
        })(),
    );
});

self.addEventListener('activate', (event) => {
    event.waitUntil(
        (async () => {
            const keys = await caches.keys();
            await Promise.all(
                keys.filter((key) => key.startsWith('chhapo-') && key !== ASSETS && key !== PAGES).map((key) => caches.delete(key)),
            );
            await self.clients.claim();
        })(),
    );
});

function isStaffPage(url) {
    return url.pathname === '/staff' || url.pathname.startsWith('/staff/');
}

self.addEventListener('fetch', (event) => {
    const request = event.request;
    if (request.method !== 'GET') return;

    const url = new URL(request.url);
    if (url.origin !== self.location.origin) return;

    // Built files have a hash in their name, so a cached copy never goes
    // stale.
    if (url.pathname.startsWith('/build/assets/')) {
        event.respondWith(
            (async () => {
                const cache = await caches.open(ASSETS);
                const cached = await cache.match(request);
                if (cached) return cached;
                const response = await fetch(request);
                if (response.ok && response.type === 'basic') {
                    await cache.put(request, response.clone());
                }
                return response;
            })(),
        );
        return;
    }

    if (url.pathname === '/icons/icon-192.png') {
        event.respondWith(caches.match(request).then((cached) => cached || fetch(request)));
        return;
    }

    // Staff pages always come from the network; the offline page only
    // stands in when the network is down. Nothing else is touched.
    if (request.mode === 'navigate' && isStaffPage(url)) {
        event.respondWith(fetch(request).catch(async () => (await caches.match(OFFLINE_URL)) || Response.error()));
    }
});
`
