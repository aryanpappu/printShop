# Chhapo

**Chhapo** (छापो, "print") is a web app for neighbourhood print shops. A customer scans the shop's QR code, uploads PDFs or photos from their phone, picks how they want them printed, and walks to the counter when the shop marks the order ready. The shop works from a live queue instead of a pile of WhatsApp messages and pen drives.

> [!WARNING]
> Chhapo is built on **[Laravel for Go](https://laravel.com/go/docs)**, which is in **beta** (this project uses `go.laravel.com` v0.3.0). Its APIs can still change between releases, so pin the version and read the upgrade notes before you bump it.

## Features

**For customers** (no account needed)

- Open a shop's order page by scanning its QR code (`/s/{shop}`).
- Upload PDFs, JPGs, PNGs or WebP photos, up to 25 MB each. Chhapo counts the pages in each PDF straight away.
- Choose paper size (A4, A3, Legal), black & white or colour, single or double sided, number of copies and binding (staple, spiral, hard), for the whole order or file by file.
- Put up to 12 photos on one colour **photo sheet**.
- See the price before ordering. The server recalculates every total, so the page can't be tricked into a lower price.
- Follow the order on its status page (`/orders/{id}`), which refreshes itself until the order is collected.
- Pay at the counter.

**For the shop**

- Staff sign in at `/login` and see a live queue of orders at `/staff`.
- Move each order through **Pending → Printing → Ready → Collected** (or cancel it), mark it paid, and download its files.
- The owner sets the price list (per page, binding, photo-sheet fee) and prints the shop's QR code at `/staff/settings`.

The product and technical plan, including the roadmap, is in [docs/PLAN.md](docs/PLAN.md).

## Tech stack

- [Laravel for Go](https://laravel.com/go/docs) (beta), Go 1.27
- [Inertia](https://inertiajs.com) v3, React 19, TypeScript, [MUI](https://mui.com) (Material UI) v7, built with Vite Plus
- PostgreSQL 16
- [pdfcpu](https://github.com/pdfcpu/pdfcpu) for PDF page counting
- Docker Compose with nginx for deployment

## Quick start with Docker

You need Docker with the Compose plugin. Nothing else has to be installed on the host.

```shell
git clone https://github.com/aryanpappu/printShop.git chhapo
cd chhapo
cp .env.example .env
docker compose build
```

### Generate an APP_KEY

`APP_KEY` encrypts cookies and sessions, and the app won't start without it. Generate one and paste it into `.env`:

```shell
docker compose run --rm --no-deps app key:generate --show
# base64:...  -> copy into .env as APP_KEY=base64:...
```

If you have Go 1.27 installed, `go run . key:generate --show` prints a key too. Use a different key for each environment and never commit it.

### Start the stack

```shell
docker compose up -d
```

Then open:

| URL | What it is |
| --- | --- |
| http://localhost:8080 | Home page |
| http://localhost:8080/s/demo | The demo shop's customer order page (what its QR code opens) |
| http://localhost:8080/login | Staff sign-in |
| http://localhost:8080/up | Health check |

The stack has four services:

| Service | What it does |
| --- | --- |
| `db` | PostgreSQL 16, data kept in the `pgdata` volume |
| `app` | The Chhapo binary. On start it runs `migrate --force` and the idempotent `db:seed --force`, then serves HTTP on port 8000 |
| `queue` | `queue:work`, the background job worker |
| `web` | nginx on host port 8080 (`HTTP_PORT`), proxying to `app:8000`, with a 30 MB upload limit |

Uploaded files live on the `storage` volume (`/app/storage`), shared by `app` and `queue`. Stop the stack with `docker compose down`; add `-v` only if you also want to delete the database and the uploads.

### Demo login

The seeder creates a demo shop (slug `demo`) and its owner:

- Email: `owner@chhapo.test`
- Password: `password`

Set `SEED_OWNER_EMAIL` and `SEED_OWNER_PASSWORD` in `.env` before the first start to choose your own. The seeder never changes a user or shop that already exists.

### Using it from phones on the shop Wi-Fi

In production mode Laravel only answers requests for the host in `APP_URL`, and the shop's QR code must point at an address phones can reach. In Docker that address comes from `DOCKER_APP_URL`. Set it to the address phones can reach, for example the computer's LAN address, then restart:

```shell
# .env
DOCKER_APP_URL=http://192.168.1.10:8080
```

```shell
docker compose up -d
```

For a public deployment, put HTTPS in front of nginx (a load balancer, Caddy or Cloudflare) and set `DOCKER_APP_URL=https://your-domain`. The app trusts `X-Forwarded-*` headers from private networks (see `bootstrap/app.go`).

### Useful commands

```shell
docker compose logs -f app queue                 # follow the logs
docker compose exec app chhapo-entrypoint migrate:status
docker compose run --rm app db:seed --force      # re-run the seeder
docker compose run --rm app route:list
docker compose build && docker compose up -d     # deploy a new version
```

The image's entrypoint (`docker/entrypoint.sh`) accepts `serve` (default), `queue`, `healthcheck`, or any command of the binary.

## Local development

You need:

- Go 1.27
- Node.js 22.18+ (or 24.11+) and npm
- PostgreSQL 16 (a local install, or `docker run -d --name chhapo-pg -e POSTGRES_PASSWORD=postgres -p 5432:5432 postgres:16-alpine`)

```shell
cp .env.example .env
go run . key:generate          # writes APP_KEY into .env
createdb chhapo                # or create it in your Postgres tool; see DATABASE_URL in .env
npm install
go run . migrate
go run . db:seed
npm run dev
```

`npm run dev` starts three processes together: the Go server with live reload ([Air](https://github.com/air-verse/air), configured in `.air.toml`), a queue worker, and the Vite dev server. Open http://localhost:8000 and the demo shop at http://localhost:8000/s/demo.

To try the order page from your phone during development, run the server on your LAN address and set `APP_URL` to match.

## Tests and checks

```shell
go test ./...            # Go unit and feature tests
npm run types:check      # TypeScript
npm run check            # lint and format check (Vite Plus)
go vet ./...
```

Feature tests use PostgreSQL: each test package borrows a numbered copy of the database in `DATABASE_URL` (`chhapo_test_1`, `chhapo_test_2`, ...), so the database user needs permission to create databases.

## Project layout

```text
bootstrap/app.go        application options: routes, middleware, migrations, seeders, jobs
routes/                 web.go (pages), api.go (uploads), channels.go
handlers/               one package per resource
  orders/               customer order page, placing an order, order status
  uploads/              POST /api/shops/{shop}/uploads
  queue/                staff queue
  shoporders/           staff status and payment updates
  orderfiles/           staff file downloads
  settings/             owner price list and QR code
  sessions/             sign-in and sign-out
actions/                shop and order domain actions (opening a shop, placing an order)
models/                 Shop, User, Order, OrderItem, Upload, price models
support/pricing/        price calculation in paisa
support/pages/          PDF and photo page counting
database/migrations/    schema
database/seeders/       demo shop and owner
resources/js/           Inertia React pages, layouts and components
resources/views/        root HTML template (embedded in the binary)
tests/                  Go feature tests
docker/                 nginx config and container entrypoint
docs/PLAN.md            product and technical plan, roadmap
```

## Building without Docker

```shell
npm ci && npm run build      # writes public/build
go build -o app .
```

Copy `app`, `public/` and `storage/` to the server, keep them side by side, and run from that directory:

```shell
./app migrate --force
./app db:seed --force
./app                 # serve (SERVER_HOST=0.0.0.0 SERVER_PORT=8000)
./app queue:work      # in a second process
```

Set at least `APP_ENV=production`, `APP_DEBUG=false`, `APP_KEY`, `APP_URL` and `DATABASE_URL`. See the framework's [deployment guide](https://laravel.com/go/docs/deployment).

## Roadmap

Online payment (eSewa, Khalti), SMS when an order is ready, live updates over WebSockets, page ranges, Word-to-PDF conversion, S3 storage, and later multi-shop sign-up and printer integration. Details in [docs/PLAN.md](docs/PLAN.md#roadmap).

## License

MIT. See [LICENSE.md](LICENSE.md).
