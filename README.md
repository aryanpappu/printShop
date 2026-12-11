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
- Send **Word or PowerPoint** files (.docx, .pptx, .doc, .ppt, .odt, .odp). The shop's server turns each into a PDF, counts its pages and shows "Converting…" on the file until it's ready (see [Word and PowerPoint files](#word-and-powerpoint-files)).
- Print only some pages of a file, such as `1-5, 8`. The price counts only those pages, and staff see the range on the order.
- Order **passport-size photos** (35 × 45 mm): pick one photo and 8 or 16 copies per A4 sheet. Staff download a print-ready PDF at exact size with cut marks.
- See a small preview of each file's first page.
- See whether the shop is open now and when it next opens, and the shop's opening hours, holidays and map link on the order's status page.
- See the price before ordering. The server recalculates every total, so the page can't be tricked into a lower price.
- Follow the order on its status page (`/orders/{id}`), which refreshes itself until the order is collected.
- Pay at the counter.
- Get the shop's **bulk discount** automatically on big orders, or tick "I'm a student" for the student rate (shown with an ID at the counter). The larger discount applies; they never add up.

**For the shop**

- Staff sign in at `/login` and see a live queue of orders at `/staff`.
- Move each order through **Pending → Printing → Ready → Collected** (or cancel it), mark it paid, and download its files.
- The owner sets the price list (per page, binding, photo-sheet fee) and prints the shop's QR code at `/staff/settings`.
- The owner sets the shop's weekly opening hours, dated closures such as Dashain or Tihar, a Google Maps link and the price of a set of 8 passport-size photos in the same settings page. Customers can still order while the shop is closed; the order page tells them when it'll be printed.
- Search every order the shop has taken at `/staff/orders` (by code, customer name or phone, filtered by status and day), and open any order to download its files or change its status and payment.
- When an order is marked **Ready**, the customer gets a text message if they left a phone number (see [SMS](#sms)).
- The owner sees takings at `/staff/reports`: orders, collected, cancelled, revenue collected and unpaid amounts for any date range (days counted in Nepal time), day by day, with pages printed by paper size and colour, and a CSV download.
- The owner manages the team at `/staff/team`: add staff or co-owners with a starting password, change roles, set a new password for someone who's locked out, and remove people. A shop always keeps at least one owner.
- Everyone changes their own name, email and password at `/staff/account` (the current password is needed to change the email or password).
- The owner sets **discounts** in the settings page: up to 5 bulk tiers by pages printed (pages × copies) and a student rate. Both come off per-page printing only, never binding, photo sheets or services, and an order gets the larger one. Orders show the discount line, and student orders show "Student – check ID" to staff.
- The owner records **expenses** at `/staff/expenses` (paper, toner/ink, electricity, rent, salary, repairs, other). Reports show income, expenses and profit for the period, and the CSV has them per day.
- Reports also show **busy hours and weekdays** (Nepal time), the most-used paper/colour/sides and binding, top services, online vs counter orders and discounts given.
- The owner sees the shop's **activity log** at `/staff/activity`: sign-ins and failed sign-ins, order status and payment changes, counter orders, price, settings, discount, service, team, password and two-step sign-in changes, filterable by date, kind and person.
- Anyone can turn on **two-step sign-in** (an authenticator app code after the password) at `/staff/account`, with 10 one-time recovery codes.
- On Android, staff can **install** the staff pages as an app from the browser menu. Built files are cached and an offline page shows when the shop's internet is down; orders and files are never stored on the phone.

**For the platform admin**

- Admins see every shop with its order counts at `/admin`, open a new shop together with its first owner, and pause or resume a shop's online orders.
- With `SIGNUP_ENABLED=true`, shops sign themselves up at `/signup` and wait as **pending** (the owner can set prices, but customers can't order and the shop isn't listed) until an admin approves it at `/admin`. Admins can also suspend and reactivate shops.
- Admins see every shop's activity at `/admin/activity`, and can turn off a member's two-step sign-in when they've lost their phone (recorded in the log).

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
# edit .env: set POSTGRES_PASSWORD (letters and digits) - compose refuses to start without it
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
| http://localhost:8080/s/demo | The demo shop's customer order page (with `DEMO_MODE=true`) |
| http://localhost:8080/login | Staff sign-in |
| http://localhost:8080/up | Health check (the process is up) |
| http://localhost:8080/ready | Readiness check (the database answers too; `503` if not) |

The stack has five services (plus a one-off `backup` service, see [Operations](#operations)):

| Service | What it does |
| --- | --- |
| `db` | PostgreSQL 16, data kept in the `pgdata` volume |
| `app` | The Chhapo binary. On start it runs `migrate --force` (and `db:seed --force` when `RUN_SEEDERS=true` or `DEMO_MODE=true`), then serves HTTP on port 8000 |
| `queue` | `queue:work`, the background job worker |
| `scheduler` | `schedule:work`, which runs scheduled tasks such as the hourly `uploads:prune` |
| `web` | nginx on host port 8080 (`HTTP_PORT`), proxying to `app:8000`, with a 30 MB upload limit and its own rate limits on uploads and sign-ins |

Uploaded files live on the `storage` volume (`/app/storage`), shared by `app`, `queue` and `scheduler`. Stop the stack with `docker compose down`; add `-v` only if you also want to delete the database and the uploads.

### The first admin

A new stack has no accounts. Create the platform admin (who signs in at `/login`, manages every shop at `/admin` and opens shops with their first owner) with:

```shell
docker compose run --rm app admin:create you@example.com --name "Your Name"
```

It asks for the password (at least 8 characters) without echoing it. `--promote` makes an existing account an admin instead, without changing its password. Without Docker: `go run . admin:create you@example.com`.

The seeder can create an admin too, from `SEED_ADMIN_EMAIL` and `SEED_ADMIN_PASSWORD`, but only when no account has that email yet; if one does, seeding fails instead of changing it. In production it refuses an empty, short or default password.

### Demo mode

`DEMO_MODE=true` turns the stack into a public demo:

- the seeder (run on start in demo mode) creates the demo shop (slug `demo`, order page `/s/demo`) with about ten open orders across New, Printing and Ready and three weeks of history, so the queue and Reports have something to show;
- it creates two demo logins, `owner@chhapo.test` (owner) and `staff@chhapo.test` (counter staff), with the password `password` unless `SEED_OWNER_PASSWORD` is set (`SEED_OWNER_EMAIL` and `DEMO_STAFF_EMAIL` change the emails);
- the login page lists those logins with one-tap sign-in buttons, and their email and password can't be changed;
- the home page lists the shops;
- `demo:reset` puts the demo shop, its orders and both logins back every night at 02:00 Nepal time (the `scheduler` service runs it). Run it by hand with `docker compose run --rm app demo:reset`.

Never turn demo mode on for a real shop. Outside demo mode, production (`APP_ENV=production`) seeds no demo data, and local development seeds the same demo shop and logins for convenience.

### Using it from phones on the shop Wi-Fi

In production mode Laravel only answers requests for the host in `APP_URL`, and the shop's QR code must point at an address phones can reach. In Docker that address comes from `DOCKER_APP_URL`. Set it to the address phones can reach, for example the computer's LAN address, then restart:

```shell
# .env
DOCKER_APP_URL=http://192.168.1.10:8080
```

```shell
docker compose up -d
```

The QR code on `/staff/settings` always points at `APP_URL` (`DOCKER_APP_URL` in Docker), whatever address staff opened the page from, so a poster printed from `localhost` still works on customers' phones.

### HTTPS and proxies

For a public deployment, put HTTPS in front of nginx (Caddy, a load balancer, or a Cloudflare tunnel) and set `DOCKER_APP_URL=https://your-domain`.

- The proxy in front must send `X-Forwarded-Proto: https`. nginx passes that on (only `http` or `https`; anything else becomes nginx's own scheme), and the app then marks the session and XSRF cookies `Secure` and builds `https://` redirects. If your proxy can't send it, set `SESSION_SECURE_COOKIE=true` to force `Secure` cookies.
- nginx replaces `X-Forwarded-For` with the address that connected to it, and sets `X-Forwarded-Host` itself and removes `Forwarded`, so visitors can't forge their address to dodge rate limits. If a proxy sits in front of nginx, uncomment `set_real_ip_from` at the top of `docker/nginx.conf` with that proxy's address, or every visitor shares one rate limit.
- The app accepts forwarded headers only from the addresses in `TRUSTED_PROXIES` (comma-separated IPs or CIDR ranges). The default is loopback only (`127.0.0.0/8,::1/128`), which suits a tunnel or proxy on the same machine as a bare binary. The Docker stack adds the network nginx and the app share (`EDGE_SUBNET`, default `172.31.253.0/28`; change it if it clashes with a network on your host).

### Useful commands

```shell
docker compose logs -f app queue                 # follow the logs
docker compose exec app chhapo-entrypoint migrate:status
docker compose run --rm app admin:create you@example.com
docker compose run --rm app db:seed --force      # re-run the seeder
docker compose run --rm app route:list
docker compose build && docker compose up -d     # deploy a new version
```

The image's entrypoint (`docker/entrypoint.sh`) accepts `serve` (default), `queue`, `scheduler`, `healthcheck` (or `healthcheck queue` / `healthcheck scheduler`, see below), or any command of the binary.

## Operations

### What runs where

Every service restarts on failure (`restart: unless-stopped`), has a health check, a memory cap (`APP_MEMORY_LIMIT`, `QUEUE_MEMORY_LIMIT`, `SCHEDULER_MEMORY_LIMIT`, `WEB_MEMORY_LIMIT`, `DB_MEMORY_LIMIT`, with matching Go heap targets `APP_GOMEMLIMIT`, `QUEUE_GOMEMLIMIT`, `SCHEDULER_GOMEMLIMIT`), and Docker keeps its logs in rotated files (5 × 10 MB per container). Point a load balancer or uptime monitor at `/up` (process alive) or `/ready` (database reachable).

- `app` and `web` are checked over HTTP (`/up`).
- `scheduler` writes a heartbeat file every minute and queues a small heartbeat job, which `queue` runs and which writes the queue's own heartbeat (in `storage/framework/heartbeats/`). Each container's check fails when its heartbeat is more than 5 minutes old (`HEARTBEAT_MAX_AGE`), so `docker compose ps` shows a stuck worker or scheduler as `unhealthy`. When both are unhealthy, look at the scheduler first.
- The Go containers run as an unprivileged user with a read-only filesystem, no Linux capabilities and `no-new-privileges`; they write only to the `storage` volume (large uploads are spooled to `storage/framework/tmp`) and a 16 MB `/tmp`. nginx runs read-only too, with only the capabilities it needs to bind port 80 and drop to its own user. Base images are pinned by tag, not digest, so `docker compose build --pull` picks up security fixes.

### Logs

The app logs JSON lines to stderr in Docker (`LOG_FORMAT=json`); nginx writes one JSON access-log line per request with the same `request_id` the app returns in `X-Request-Id`. Order events are logged as `Order placed.`, `Order status changed.` and `Order payment_status changed.` with the order ID, code and shop ID, never the customer's name or phone. nginx logs the path without its query string (staff searches carry names and phones) and logs order links as `/orders/:id`, since they work like passwords. Laravel's own per-request lines are at debug level in production; set `LOG_LEVEL=info,web=debug` to see them.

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

### File storage (S3)

Uploads, converted PDFs, previews and shops' payment QR images go to the disk `FILESYSTEM_DISK` names: `local` (the `storage` volume) by default, or `s3`. For Amazon S3 or an S3-compatible service (Cloudflare R2, MinIO, DigitalOcean Spaces, Backblaze B2) set in `.env`:

| Variable | Example |
| --- | --- |
| `FILESYSTEM_DISK` | `s3` |
| `AWS_BUCKET` | `chhapo-files` (keep it private) |
| `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` | the bucket's access key |
| `AWS_DEFAULT_REGION` | `ap-south-1` (`auto` for R2) |
| `AWS_ENDPOINT` | only for non-Amazon services, e.g. `https://<account>.r2.cloudflarestorage.com` |
| `AWS_USE_PATH_STYLE_ENDPOINT` | `true` for MinIO and most S3-compatible services |

The app streams every file through itself (staff need to be signed in), so the bucket never needs to be public. The app refuses to start if `FILESYSTEM_DISK=s3` and `AWS_BUCKET` is empty. Switching doesn't move files already stored; old orders' files stay where they were until retention deletes them, so switch on a quiet day or copy `storage/app/private` into the bucket first. The free-space check (`UPLOAD_MIN_FREE_MB`) applies only to the local disk.

### Activity log

Sign-ins, failed sign-ins and changes to orders, prices, settings, discounts, services, expenses, the team, passwords, two-step sign-in and shops are recorded in `audit_logs`. Entries keep who, which shop, what changed and the visitor's network (the address cut to its /24 for IPv4 or /48 for IPv6), never customers' phone numbers. Owners read their shop's log at `/staff/activity`; platform admins read everything at `/admin/activity`. `audit:prune` (daily at 03:30) deletes entries older than `AUDIT_LOG_DAYS` (365; 0 keeps them).

### Two-step sign-in

Two-step sign-in uses standard time-based codes (TOTP, RFC 6238: SHA-1, 6 digits, 30 seconds), so any authenticator app works. The secret is encrypted with `APP_KEY`; recovery codes are stored hashed and each works once. After the password, the sign-in waits up to 5 minutes for the code, allows 5 wrong codes before starting over, and a code can't be used twice. Demo logins can't turn it on. A platform admin can turn it off for a member who lost their phone at `/admin`.

### Shop sign-up

`SIGNUP_ENABLED=true` opens `/signup` (off by default, also in `DEMO_MODE`). It asks for the shop's name, web address, address and phone and the owner's name, email and password, and a "use Chhapo fairly" checkbox. It is limited to 6 sign-ups a minute and 20 a day per address, and has a hidden field that turns bots away. New shops are pending until a platform admin approves them at `/admin`. There's no billing yet; a monthly fee through Fonepay or eSewa is a later step.

### Installable staff app

`/manifest.webmanifest`, `/icons/icon-192.png`, `/icons/icon-512.png` (drawn from the logo colours) and the service worker `/sw.js` let Android install the staff pages. The worker caches only the hashed files under `/build/` and the `/offline` page, which it shows when a staff page can't be reached; pages, order data, uploads and downloads always come from the network. It's registered only on the staff pages and the order page. Taking counter orders while offline is a later step.

### Word and PowerPoint files

Customers' Word, PowerPoint and OpenDocument files are converted to PDF by LibreOffice (`soffice --headless`) in a queue job, one file at a time per stack, each run with its own throwaway profile under `TMPDIR`, a time limit (`OFFICE_TIMEOUT_SECONDS`, default 120) and its whole process group killed when it ends. Staff print the PDF and can still download the original.

- The Docker image installs LibreOffice (Writer and Impress without their desktop parts, plus Carlito/Caladea/Liberation and Devanagari fonts). That adds roughly **350 MB** to the image. Build a small image without it with `docker compose build --build-arg OFFICE=0` and set `OFFICE_CONVERSION=false`, which makes the order page refuse office files with a short message.
- The queue container's default memory limit is 768 MB to leave room for LibreOffice (`QUEUE_MEMORY_LIMIT`).
- Without Docker, install LibreOffice (`apt install libreoffice-writer-nogui libreoffice-impress-nogui`) on the machine that runs the queue worker, or set `SOFFICE_PATH` to the `soffice` binary.
- Files that are malformed, hold too much once unzipped (over 256 MB, or over 10,000 parts), or that LibreOffice can't open are refused or marked failed with a message for the customer.

### Tracing

The app can send traces over OpenTelemetry (OTLP) to any backend: Sentry, Grafana Cloud, Honeycomb, or your own collector. It's off by default (`OTEL_SDK_DISABLED=true`). To turn it on, set in `.env` and restart `app` and `queue`:

| Variable | Example |
| --- | --- |
| `OTEL_SDK_DISABLED` | `false` |
| `OTEL_SERVICE_NAME` | `chhapo` (the default) |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | the backend's OTLP/HTTP address, e.g. `https://otlp.example.com` (or `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` for traces only) |
| `OTEL_EXPORTER_OTLP_HEADERS` | the backend's auth header, e.g. `authorization=Bearer <token>` |
| `OTEL_TRACES_SAMPLER_ARG` | share of requests traced, `0.1` (10%) by default |

For Sentry, open the project's **Settings > Client Keys (DSN)**, copy the OTLP traces endpoint into `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` and set `OTEL_EXPORTER_OTLP_TRACES_HEADERS` to `x-sentry-auth=sentry sentry_key=<public key>` (`.env.example` has the template). The Docker stack passes all of these through `x-app-env`; add any other `OTEL_*` variable there too. Traces carry route names and timings, not form fields.

### Security

- Pages send a `Content-Security-Policy` with a fresh script nonce per request (Vite's tags carry it; styles allow inline for MUI/Emotion), `Referrer-Policy`, `Permissions-Policy`, `X-Frame-Options: SAMEORIGIN` and `X-Content-Type-Options: nosniff`. `Strict-Transport-Security` is added only when `APP_URL` starts with `https://`. The code is in `support/security`.
- Placing orders is limited per IP address to 10 a minute and 60 an hour. Uploads are limited to 40 a minute per address, must come from the app's own pages (cross-site uploads get `403`), and count against daily quotas: `UPLOAD_IP_DAILY_MB` (500) per address and `UPLOAD_SHOP_DAILY_MB` (5000) per shop. Uploads are refused with `503` while the disk has less than `UPLOAD_MIN_FREE_MB` (1024) free. Sign-ins are limited to 5 tries a minute per email and address, and 20 a minute and 100 an hour per address. nginx adds its own per-address limits on uploads and sign-ins before a body reaches the app.
- Uploads are checked by their bytes, not their names: PDFs must parse, and photos must decode as the JPEG, PNG or WebP they claim to be (and stay under 100 megapixels). PDFs with more than 100,000 objects are refused before they are parsed, and at most two PDFs are parsed at a time (others wait up to 30 seconds, then get "busy, try again"). The Go heap is capped with `GOMEMLIMIT` in Docker.
- `/api` answers cross-origin requests only from `APP_URL`'s own origin.
- The session cookie gets the `Secure` flag automatically when the request arrived over HTTPS (directly or via `X-Forwarded-Proto` from a trusted proxy, see [HTTPS and proxies](#https-and-proxies)). Set `SESSION_SECURE_COOKIE=true` to force it.
- The font is bundled with the app, so pages load nothing from third parties.
- Texts go only to Nepali (`+977`) numbers unless `SMS_ALLOW_INTERNATIONAL=true`, and each order is texted at most once when it becomes ready.
- The policy allows a service worker and manifest from the site itself (`worker-src 'self'; manifest-src 'self'`).
- Builds in `/build/` are served with `Cache-Control: public, max-age=31536000, immutable`, and nginx gzips text responses.

### Backups

`docker/backup.sh` dumps PostgreSQL with `pg_dump` (custom format, compressed) into `./backups`, and deletes dumps older than `BACKUP_KEEP_DAYS` (default 14). It runs in the `backup` service, which `docker compose up` doesn't start:

```shell
docker compose run --rm backup          # writes backups/chhapo-<UTC time>.dump
docker compose run --rm backup list
```

Schedule it with cron on the host (`crontab -e` as a user who can run `docker`), keep 14 days (`BACKUP_KEEP_DAYS=14`, the default), and copy `./backups` somewhere off the machine. Cron runs in the host's time zone; this runs at 02:15:

```cron
15 2 * * * cd /srv/chhapo && docker compose run --rm backup >> backups/backup.log 2>&1
```

Check it the next morning with `docker compose run --rm backup list` and `tail backups/backup.log`.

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
go run . db:seed               # demo shop and logins (owner@chhapo.test / staff@chhapo.test, password "password")
npm run dev
```

`npm run dev` starts three processes together: the Go server with live reload ([Air](https://github.com/air-verse/air), configured in `.air.toml`), a queue worker, and the Vite dev server. Open http://localhost:8000 and the demo shop at http://localhost:8000/s/demo.

To try the order page from your phone during development, run the server on your LAN address and set `APP_URL` to match.

## SMS

When staff mark an order **Ready**, Chhapo texts the customer "Chhapo: your order ABCDE at <shop> is ready to collect." if they left a phone number. A 10-digit Nepali mobile number such as `9800000000` is sent to `+9779800000000`; numbers that can't take a text are skipped. The text goes out from the queue worker (`queue:work`), so the counter never waits for it, and a failed send is logged and retried without undoing the status change.

Texts go only to Nepali numbers (`+977`); other numbers are skipped with a warning in the log unless `SMS_ALLOW_INTERNATIONAL=true`. An order is texted once: moving it back from Ready and then to Ready again doesn't text the customer a second time.

By default `SMS_SENDER=log`, which only writes the message to the log.

### Sparrow SMS (Nepal)

To send real texts through [Sparrow SMS](https://sparrowsms.com), set these in `.env` and restart the app and the queue worker:

| Variable | What it is |
| --- | --- |
| `SMS_SENDER` | `sparrow` |
| `SPARROW_TOKEN` | The API token from Sparrow's dashboard |
| `SPARROW_FROM` | The sender identity Sparrow approved for your account |

Chhapo posts each text to Sparrow's HTTP API (`https://api.sparrowsms.com/v2/sms/`, overridable with `SPARROW_URL`) with the 10-digit local number. A text Sparrow rejects (bad token, unknown sender, no credit) is logged and not retried; a network error or a 5xx answer is retried by the queue.

### Telnyx

To send real texts through [Telnyx](https://telnyx.com) instead, set these:

| Variable | What it is |
| --- | --- |
| `SMS_SENDER` | `telnyx` to send real messages (`log` to only log them) |
| `TELNYX_KEY` | API key from the Telnyx portal |
| `SMS_FROM` | The number or sender ID messages come from, such as `+15555550100` |
| `TELNYX_MESSAGING_PROFILE_ID` | Optional. A messaging profile; with it, `SMS_FROM` may be left empty and Telnyx picks a number from the profile |

In the Docker stack these reach the `app` and `queue` containers only through the `x-app-env` block in `docker-compose.yml`, which passes `SMS_SENDER`, `SMS_FROM`, `TELNYX_*`, `SPARROW_*` and `SMS_ALLOW_INTERNATIONAL`. To see message text in local logs, set `LOG_LEVEL=info,sms=debug`. Check that your Telnyx number can deliver to Nepali carriers before relying on it.

## Payments, receipts and credit accounts

Customers can pay on their order page in three ways, each switched on per shop in **Settings**:

- **The shop's own QR** (Fonepay, NepalQR or a bank QR). The owner uploads it in Settings; it is kept privately and served only to customers whose order is still unpaid. The customer scans it and taps **I've paid**. That never marks the order paid: staff see "Customer says paid — check your phone" on the queue card and the order page, and mark it paid (method Fonepay/QR) once the money shows in the shop's app.
- **eSewa** (ePay v2) and **Khalti** (KPG-2, orders of Rs 10 or more), once set up below. An order is marked paid only after the server confirms it with the wallet (eSewa's status API, Khalti's lookup) for the exact amount. A second payment for an already-paid order is kept as "duplicate" for a refund in the merchant portal. Orders taken at the counter, cancelled orders and orders on an account aren't paid online.

**Receipts** print from the order page and the queue card on a 58 mm or 80 mm thermal roll or A4, and the customer gets a Receipt link once the order is paid. Each shop's bill numbers start at 1 every Nepali fiscal year (Shrawan 1 to the end of Asar), like `2083/84-17`. A number is given the first time an order's receipt is opened, under a row lock, so every number is used once, none is skipped for orders that never get a bill, and orders on an account can be billed too.

**Credit accounts** (udharo, `/staff/accounts`): the owner opens accounts for schools, offices and regulars, with an optional credit limit. Staff put an unpaid order on an account from the order page and record payments; the balance is worked out from the account's entries. Taking an order off an account, or cancelling it, writes a reversal. Each account prints a statement by Nepali month.

Dates show in Bikram Sambat (BS) beside AD on receipts, staff order pages, statements and reports (BS 2068 to 2100).

## What you need to set up

### eSewa

1. Get a merchant account from eSewa. They give you a **product code** (merchant code) and a **secret key**.
2. Set `PAYMENTS_ESEWA_ENABLED=true`, `ESEWA_PRODUCT_CODE`, `ESEWA_SECRET_KEY`, and the live URLs `ESEWA_FORM_URL=https://epay.esewa.com.np/api/epay/main/v2/form` and `ESEWA_STATUS_URL=https://epay.esewa.com.np/api/epay/transaction/status/`. Restart the app.
3. Each shop switches eSewa on in **Settings → Taking payments**.

To try it first, `.env.example` has eSewa's **public sandbox** test merchant (`EPAYTEST` and its published test secret) and sandbox URLs. eSewa's docs give the test eSewa IDs and password to pay with. Those values move no real money, and a production app (`APP_ENV=production`, which the Docker stack always uses) refuses to start a payment with them.

### Khalti

1. For testing, sign up as a merchant at <https://test-admin.khalti.com> (the sign-up code it asks for is `987654`), then copy the **live secret key** shown in that test dashboard. Test wallets are `9800000000` to `9800000005` with MPIN `1111` and OTP `987654`.
2. Set `PAYMENTS_KHALTI_ENABLED=true` and `KHALTI_SECRET_KEY`. `KHALTI_BASE_URL` defaults to the sandbox, `https://dev.khalti.com/api/v2/`.
3. For real payments, sign up at <https://admin.khalti.com>, finish Khalti's merchant verification, use that dashboard's live secret key and set `KHALTI_BASE_URL=https://khalti.com/api/v2/`. A production app refuses the sandbox address.
4. Each shop switches Khalti on in **Settings → Taking payments**.

Keep the secret keys only in `.env` (or your secret store), never in the repository. `APP_URL` must be the public `https://` address, because the wallets send customers back to it.

The merchant keys are platform-wide for now: every shop's eSewa and Khalti payments go to the one merchant account above, and settling with shops is up to the operator. Per-shop merchant keys are a later step.

### Payment QR

Nothing to set up on the server. Each owner uploads the shop's QR (JPG, PNG or WebP, up to 2 MB) in **Settings → Taking payments**. It is stored on the private `local` disk.

### Receipts and VAT

In **Settings → Receipts** the owner enters the shop's 9-digit PAN or VAT number and, for a VAT-registered shop, turns on the line showing 13% VAT included in the total. Chhapo prints a **receipt / bill, not a tax invoice**: the owner must check with the Inland Revenue Department (IRD) or an accountant which bills the shop has to issue (for example IRD-approved billing software or pre-printed tax invoices) before relying on these receipts.

## Tests and checks

```shell
go test ./...            # Go unit and feature tests
npm run types:check      # TypeScript
npm run check            # lint and format check (Vite Plus)
go vet ./...
```

Feature tests use PostgreSQL: each test package borrows a numbered copy of the database in `DATABASE_URL` (`chhapo_test_1`, `chhapo_test_2`, ...), so the database user needs permission to create databases.

### Browser tests

`e2e/` holds end-to-end tests that drive the real app in Chromium with [Playwright](https://playwright.dev): a customer ordering from a phone (Pixel 7), staff working the queue and taking a counter order on a desktop, the owner's settings and reports, the order page's validation, and the staff bottom navigation on a phone. They run against a stack in demo mode and use the demo shop and logins, so they need no data of their own. CI runs them in the `e2e` job (`.github/workflows/ci.yml`) and keeps the HTML report, traces and screenshots as an artifact when a test fails.

```shell
# the stack in demo mode (OFFICE=0 builds without LibreOffice, which these tests don't need)
docker build --build-arg OFFICE=0 -t chhapo:latest .
export POSTGRES_PASSWORD=e2e-only APP_KEY="$(docker run --rm chhapo:latest key:generate --show)"
DEMO_MODE=true DOCKER_APP_URL=http://127.0.0.1:8080 SESSION_SECURE_COOKIE=false OFFICE_CONVERSION=false \
    docker compose up -d --no-build
curl -fsS http://127.0.0.1:8080/ready

npx playwright install --with-deps chromium   # once
npm run e2e                                   # all tests, phone and desktop
npm run e2e -- --project=phone                # one project; --headed or --ui to watch
npx playwright show-report                    # the HTML report of the last run
```

- `E2E_BASE_URL` is where the stack answers (default `http://127.0.0.1:8080`). In production mode the app answers only its `APP_URL` host, so use the same address for both.
- The tests sign in once per demo login and reuse that browser state (`e2e/.auth/`), which keeps them under the login rate limits. `E2E_STAFF_EMAIL`, `E2E_OWNER_EMAIL` and `E2E_PASSWORD` point them at other demo logins.
- Pages are in English for the tests: they set the `lang=en` cookie. Customer pages otherwise open in Nepali.
- Each run adds a few orders to the demo shop and changes one price back and forth. `docker compose run --rm app demo:reset` puts the demo back; `docker compose down -v` removes the stack and its data.
- The unit test run (`npm run test`) leaves `e2e/` out, and Go doesn't see it.

## Project layout

```text
bootstrap/app.go        application options: routes, middleware, trusted proxies, migrations, seeders, jobs
routes/                 web.go (pages), api.go (uploads), ops.go (/ready), accounts.go, counter.go, reporting.go
handlers/               one package per resource (`go run . route:list` lists every route)
  home/                 home page (and the shop list in demo mode)
  orders/               customer order page, placing an order, order status
  uploads/              POST /api/shops/{shop}/uploads
  queue/                staff queue
  counterorders/        walk-in orders taken at the counter
  services/             the shop's service catalogue
  shoporders/           staff order history, order detail, status and payment updates
  orderfiles/, orderzip/  staff file downloads (one file, or all as a ZIP)
  reports/              owner reports and CSV export
  settings/             owner price list and QR code
  team/                 owner manages staff and co-owners
  memberpasswords/      owner sets a new password for a team member
  account/, passwords/  everyone's own name, email and password
  adminshops/           platform admin: every shop, opening shops
  sessions/             sign-in (with demo logins in demo mode) and sign-out
actions/                shop and order domain actions (opening a shop, placing an order, reports)
events/, listeners/     order status events, the order log and the "ready" text listener
notifications/          customer notifications (SMS: log, Telnyx, Sparrow)
models/                 Shop, User, Order, OrderItem, Upload, price models, abilities
support/pricing/        price calculation in paisa, with overflow checks
support/pages/          PDF and photo page counting, upload content checks
support/security/       security headers (CSP nonce), trusted proxies, the order rate limit
support/heartbeat/      queue and scheduler heartbeats for the Docker health checks
commands/               console commands (admin:create, demo:reset, uploads:prune) and the schedule
database/migrations/    schema
database/seeders/       demo shop, demo orders and logins, optional admin
resources/js/           Inertia React pages, layouts and components
resources/views/        root HTML template (embedded in the binary)
tests/                  Go feature tests
docker/                 nginx config, container entrypoint, Postgres backup script
deploy/deploy.sh        build here and deploy to a server over SSH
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
./app admin:create you@example.com
./app                 # serve (SERVER_HOST=0.0.0.0 SERVER_PORT=8000)
./app queue:work      # in a second process
./app schedule:work   # in a third (or cron: * * * * * ./app schedule:run)
```

Set at least `APP_ENV=production`, `APP_DEBUG=false`, `APP_KEY`, `APP_URL` and `DATABASE_URL`. If a proxy or tunnel on another machine forwards to the app, add its address to `TRUSTED_PROXIES`. See the framework's [deployment guide](https://laravel.com/go/docs/deployment).

### Deploy script

`deploy/deploy.sh` does the above from your machine over SSH: it builds the frontend and a Linux binary (`GOARCH=arm64` by default, `amd64` for most cloud servers), copies them with `rsync`, runs `migrate --force` with the new binary, swaps it in, restarts the systemd units and waits until `/ready` answers. Settings come from the environment or `deploy/.env.deploy` (not committed):

```shell
DEPLOY_HOST=deploy@203.0.113.10 \
DEPLOY_PATH=/srv/chhapo \
DEPLOY_URL=https://print.example.com \
deploy/deploy.sh
```

`DEPLOY_SERVICE` (default `chhapo`) and `DEPLOY_WORKERS` (default `chhapo-queue chhapo-scheduler`) name the systemd units; the SSH user needs `sudo` for `systemctl`. `DEPLOY_MODE=compose` instead copies the source to a server that runs `docker-compose.yml`, rebuilds there and restarts the stack. `DEPLOY_DRY_RUN=1` prints the commands without running them. The script's header lists every setting.

## Roadmap

Live updates over WebSockets, offline counter orders, billing for self-signed-up shops (Fonepay/eSewa), and later printer integration. Details in [docs/PLAN.md](docs/PLAN.md#roadmap).

## License

MIT. See [LICENSE.md](LICENSE.md).
