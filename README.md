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
- Search every order the shop has taken at `/staff/orders` (by code, customer name or phone, filtered by status and day), and open any order to download its files or change its status and payment.
- When an order is marked **Ready**, the customer gets a text message if they left a phone number (see [SMS](#sms)).
- The owner sees takings at `/staff/reports`: orders, collected, cancelled, revenue collected and unpaid amounts for any date range (days counted in Nepal time), day by day, with pages printed by paper size and colour, and a CSV download.
- The owner manages the team at `/staff/team`: add staff or co-owners with a starting password, change roles, set a new password for someone who's locked out, and remove people. A shop always keeps at least one owner.
- Everyone changes their own name, email and password at `/staff/account` (the current password is needed to change the email or password).

**For the platform admin**

- Admins see every shop with its order counts at `/admin`, open a new shop together with its first owner, and pause or resume a shop's online orders.

The full feature list, with what is done, next and planned, is in [docs/FEATURES.md](docs/FEATURES.md). The product and technical plan is in [docs/PLAN.md](docs/PLAN.md).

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
| http://localhost:8080/up | Health check (the process is up) |
| http://localhost:8080/ready | Readiness check (the database answers too; `503` if not) |

The stack has five services (plus a one-off `backup` service, see [Operations](#operations)):

| Service | What it does |
| --- | --- |
| `db` | PostgreSQL 16, data kept in the `pgdata` volume |
| `app` | The Chhapo binary. On start it runs `migrate --force` and the idempotent `db:seed --force`, then serves HTTP on port 8000 |
| `queue` | `queue:work`, the background job worker |
| `scheduler` | `schedule:work`, which runs scheduled tasks such as the hourly `uploads:prune` |
| `web` | nginx on host port 8080 (`HTTP_PORT`), proxying to `app:8000`, with a 30 MB upload limit |

Uploaded files live on the `storage` volume (`/app/storage`), shared by `app`, `queue` and `scheduler`. Stop the stack with `docker compose down`; add `-v` only if you also want to delete the database and the uploads.

### Demo login

The seeder creates a demo shop (slug `demo`) and its owner:

- Email: `owner@chhapo.test`
- Password: `password`

Set `SEED_OWNER_EMAIL` and `SEED_OWNER_PASSWORD` in `.env` before the first start to choose your own. The seeder never changes a user or shop that already exists.

To get a platform admin (who logs in to `/admin`), also set `SEED_ADMIN_EMAIL` and `SEED_ADMIN_PASSWORD` (at least 8 characters) and run the seeder again. It creates that account without a shop, or makes an existing account with that email an admin without changing its password. With either variable empty, no admin is created.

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

The image's entrypoint (`docker/entrypoint.sh`) accepts `serve` (default), `queue`, `scheduler`, `healthcheck`, or any command of the binary.

## Operations

### What runs where

Every service restarts on failure (`restart: unless-stopped`), has a health check where it serves HTTP (`app`, `web`, `db`), a memory cap (`APP_MEMORY_LIMIT`, `QUEUE_MEMORY_LIMIT`, `SCHEDULER_MEMORY_LIMIT`, `WEB_MEMORY_LIMIT`, `DB_MEMORY_LIMIT`), and Docker keeps its logs in rotated files (5 × 10 MB per container). Point a load balancer or uptime monitor at `/up` (process alive) or `/ready` (database reachable).

### Logs

The app logs JSON lines to stderr in Docker (`LOG_FORMAT=json`); nginx writes one JSON access-log line per request with the same `request_id` the app returns in `X-Request-Id`. Order events are logged as `Order placed.`, `Order status changed.` and `Order payment_status changed.` with the order ID, code and shop ID, never the customer's name or phone. Laravel's own per-request lines are at debug level in production; set `LOG_LEVEL=info,web=debug` to see them.

```shell
docker compose logs -f app queue scheduler web
docker compose logs app | grep '"Order placed."'
```

Server errors are logged with `APP_DEBUG=false` (always, in Docker), so visitors see a plain error page and never a message or stack trace.

### File retention

Customers' files are deleted on a schedule (`uploads:prune`, hourly, run by the `scheduler` service):

- uploads that never made it onto an order are deleted after `UPLOAD_ORPHAN_HOURS` (default 24);
- the files of orders **collected or cancelled** more than `UPLOAD_RETENTION_DAYS` ago (default 7) are deleted. The order and its line items stay for the shop's records, and the upload is marked `purged_at`; downloading it answers `410 Gone` with a short explanation. `UPLOAD_RETENTION_DAYS=0` keeps those files.

Run it by hand with `docker compose exec app ./app uploads:prune`, and list the schedule with `docker compose exec app ./app schedule:list`.

### Security

- Pages send a `Content-Security-Policy` with a fresh script nonce per request (Vite's tags carry it; styles allow inline for MUI/Emotion), `Referrer-Policy`, `Permissions-Policy`, `X-Frame-Options: SAMEORIGIN` and `X-Content-Type-Options: nosniff`. `Strict-Transport-Security` is added only when `APP_URL` starts with `https://`. The code is in `support/security`.
- Placing orders is limited per IP address to 10 a minute and 60 an hour; uploads to 60 a minute; staff logins to 5 failed tries a minute.
- Uploads are checked by their bytes, not their names: PDFs must parse, and photos must decode as the JPEG, PNG or WebP they claim to be (and stay under 100 megapixels).
- The session cookie gets the `Secure` flag automatically when the request arrived over HTTPS (directly or via `X-Forwarded-Proto` from the proxy). Set `SESSION_SECURE_COOKIE=true` to force it.
- Builds in `/build/` are served with `Cache-Control: public, max-age=31536000, immutable`, and nginx gzips text responses.

### Backups

`docker/backup.sh` dumps PostgreSQL with `pg_dump` (custom format, compressed) into `./backups`, and deletes dumps older than `BACKUP_KEEP_DAYS` (default 14). It runs in the `backup` service, which `docker compose up` doesn't start:

```shell
docker compose run --rm backup          # writes backups/chhapo-<UTC time>.dump
docker compose run --rm backup list
```

Schedule it with cron on the host, and copy `./backups` somewhere off the machine:

```cron
15 2 * * * cd /srv/chhapo && docker compose run --rm backup >> backups/backup.log 2>&1
```

Uploaded files are short-lived by design (see File retention), so the database is what matters. To keep the files too: `docker compose run --rm --no-deps --user root -v "$PWD/backups:/backups" --entrypoint tar app czf /backups/storage-$(date +%F).tgz -C /app storage/app`.

### Restoring a backup

1. Stop everything that writes to the database: `docker compose stop app queue scheduler web`.
2. Restore the dump (it replaces the current data, table by table, in one transaction):

   ```shell
   docker compose run --rm backup restore chhapo-20261211T021500Z.dump
   ```

3. Start the stack again: `docker compose up -d`. Migrations newer than the dump run on start.

To restore onto a new machine, start only the database first (`docker compose up -d db`), restore, then `docker compose up -d`.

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

## SMS

When staff mark an order **Ready**, Chhapo texts the customer "Chhapo: your order ABCDE at <shop> is ready to collect." if they left a phone number. A 10-digit Nepali mobile number such as `9800000000` is sent to `+9779800000000`; numbers that can't take a text are skipped. The text goes out from the queue worker (`queue:work`), so the counter never waits for it, and a failed send is logged and retried without undoing the status change.

By default `SMS_SENDER=log`, which only writes the message to the log. To send real texts through [Telnyx](https://telnyx.com), set these in `.env` and restart the app and the queue worker:

| Variable | What it is |
| --- | --- |
| `SMS_SENDER` | `telnyx` to send real messages (`log` to only log them) |
| `TELNYX_KEY` | API key from the Telnyx portal |
| `SMS_FROM` | The number or sender ID messages come from, such as `+15555550100` |
| `TELNYX_MESSAGING_PROFILE_ID` | Optional. A messaging profile; with it, `SMS_FROM` may be left empty and Telnyx picks a number from the profile |

In the Docker stack these reach the `app` and `queue` containers only through the `x-app-env` block in `docker-compose.yml`, so make sure it passes `SMS_FROM`, `TELNYX_KEY` and `TELNYX_MESSAGING_PROFILE_ID` as it does `SMS_SENDER`. To see message text in local logs, set `LOG_LEVEL=info,sms=debug`. Check that your Telnyx number can deliver to Nepali carriers before relying on it.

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
routes/                 web.go (pages), api.go (uploads), ops.go (/ready), channels.go
handlers/               one package per resource
  orders/               customer order page, placing an order, order status
  uploads/              POST /api/shops/{shop}/uploads
  queue/                staff queue
  shoporders/           staff order history, order detail, status and payment updates
  reports/              owner reports and CSV export
  orderfiles/           staff file downloads
  settings/             owner price list and QR code
  sessions/             sign-in and sign-out
actions/                shop and order domain actions (opening a shop, placing an order, reports)
events/, listeners/     order status events and the "ready" text listener
notifications/          customer notifications (SMS)
models/                 Shop, User, Order, OrderItem, Upload, price models
support/pricing/        price calculation in paisa
support/pages/          PDF and photo page counting, upload content checks
support/security/       security headers (CSP nonce) and the order rate limit
commands/               console commands and the schedule (uploads:prune retention job)
database/migrations/    schema
database/seeders/       demo shop and owner
resources/js/           Inertia React pages, layouts and components
resources/views/        root HTML template (embedded in the binary)
tests/                  Go feature tests
docker/                 nginx config, container entrypoint, Postgres backup script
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
./app schedule:work   # in a third (or cron: * * * * * ./app schedule:run)
```

Set at least `APP_ENV=production`, `APP_DEBUG=false`, `APP_KEY`, `APP_URL` and `DATABASE_URL`. See the framework's [deployment guide](https://laravel.com/go/docs/deployment).

## Roadmap

Online payment (eSewa, Khalti), live updates over WebSockets, page ranges, Word-to-PDF conversion, S3 storage, and later multi-shop sign-up and printer integration. Details in [docs/PLAN.md](docs/PLAN.md#roadmap).

## License

MIT. See [LICENSE.md](LICENSE.md).
