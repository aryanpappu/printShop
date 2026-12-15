# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

@AGENTS.md

## What this is

**Chhapo** is a print-shop ordering app. Customers scan a shop's QR code (`/s/{shop}`), upload PDFs and photos, and place an order without an account. Shop staff work the order queue at `/staff`. Platform admins manage shops at `/admin`. The product plan is in `docs/PLAN.md` and the feature status (done, next, planned) is in `docs/FEATURES.md`. Update FEATURES.md when you ship a feature.

The app runs on **Laravel for Go v0.3.0 (beta)**. Its APIs differ from Laravel PHP. Read the version-matched docs through the `writing-laravel-go-apps` skill rather than guessing.

## Commands

```shell
npm run dev                                   # Go server (Air live reload) + queue worker + Vite, on :8000
go test ./...                                 # needs PostgreSQL at DATABASE_URL
go test ./tests/feature -run TestPlacingAPerFileOrder   # a single test (names are descriptive sentences)
go test ./support/pricing                     # pure unit tests, no DB needed
go vet ./... && gofmt -w .
npm run types:check && npm run check          # tsc + Vite Plus lint/format (check:fix to fix)
go run . migrate | db:seed | route:list | uploads:prune | schedule:list
go run . admin:create you@example.com [--promote]   # platform admin (asks for the password)
go run . demo:reset                           # put the demo shop back (DEMO_MODE or non-production only)
```

- Feature tests need a running PostgreSQL 16 and an `APP_KEY`. Each test package clones the `DATABASE_URL` database into `chhapo_test_N`, so the DB user must be allowed to create databases. `tests.New` (in `tests/tests.go`) runs with a sync queue, memory session and cache, `SMS_SENDER=log` and `RefreshDatabase`. Feature tests should use the helpers in `tests/feature/helpers_test.go`: `newClient` (with a fake local disk), `openShop` (which also creates the default price list), `staffOf`, `ownerOf`, and `pdf(n)` for a valid n-page PDF.
- CI (`.github/workflows/ci.yml`) runs types:check, check, build, `gofmt -l`, vet and test against Postgres, then builds the Docker image and smoke-tests the stack (`/ready` through nginx). Actions are pinned by commit SHA.
- Demo logins after seeding (local development or `DEMO_MODE=true`): `owner@chhapo.test` and `staff@chhapo.test`, password `password`, shop slug `demo`. With `DEMO_MODE=true` the login page lists them, their email and password can't be changed, and `demo:reset` runs nightly at 02:00 Nepal time.

## Architecture

- **Request flow:** `routes/*.go` → `handlers/<resource>` (thin, CRUD verbs only) → `actions/` for domain logic that spans models (`PlaceOrder`, `OpenShop`, `OpenShopWithOwner`, `AddMember`, `BuildReport`, ...). Routes are split by area: `web.go` (customer and core staff routes), `accounts.go` (team, account, admin), `reporting.go`, `api.go` (customer uploads), `counter.go` (counter orders, staff uploads, services), and `ops.go` (`/ready`, registered as `Bare`).
- **Multi-tenancy by shop:** a `User` has a nullable `ShopID` and a `Role` (`owner`/`staff`). `SuperAdmin` users may have no shop. Every staff query must be scoped with `WhereEq("shop_id", *user.ShopID)`. Staff handlers load the user's shop with `models.StaffShop(r, ability)` (403 when the user has no shop; pass `nil` when working there is enough). Authorization uses `auth.Ability[User]` functions kept beside the models, such as `models.ManageShopSettings`, `models.ViewReports` (owner-only) and the account abilities in `models/accounts.go`. Use `user.WorksAt(shopID)` for checks.
- **Order lifecycle:** `Pending → Printing → Ready → Collected` or `Cancelled`. Allowed moves live in `models.OrderStatus.CanMoveTo`. Status changes lock the order row (`LockForUpdate`) so two staff can't race. Moving to Ready fires an event (`events/`); `NotifyCustomerWhenReady` (`listeners/notify_customer.go`) is a synchronous listener that sets `orders.ready_notified_at` (so each order is texted once) and queues the SMS notification through `notifications/` (`log`, Telnyx, or Sparrow via `SMS_SENDER=sparrow`). Only `+977` numbers are texted unless `SMS_ALLOW_INTERNATIONAL=true`. A cancelled order's payment can't change, and reports' revenue leaves cancelled orders out. `listeners/order_log.go` logs order events without customer personal data. A failed SMS must never roll back a status change.
- **Uploads:** files are uploaded before the order exists (`POST /api/shops/{shop}/uploads`). `PlaceOrder` later claims them per shop. `support/pages` counts PDF pages (pdfcpu) and checks file content by its bytes, not its extension. The hourly `uploads:prune` job (`commands/`) deletes orphan uploads and the files of finished orders, then sets `purged_at` (downloads answer 410).
- **Pricing:** `support/pricing` works in **paisa (int64)**, never floats, with overflow-checked `Mul`/`Add` (`ErrTooLarge`). The server always recalculates totals. `resources/js/lib/pricing.ts` mirrors that logic only for the preview, so keep the two in sync when rates or rules change.
- **Reports** count days in Nepal time (`Asia/Kathmandu`, see `actions/reports.go`).
- **Security:** `support/security` adds a CSP with a per-request nonce (prepended in `bootstrap/app.go` so Inertia error pages get it too) and throttles order placement. Accounts and passwords have route-level throttles in `routes/accounts.go`; sign-in is throttled per email+address and per address in `handlers/sessions`. Forwarded headers are trusted only from `TRUSTED_PROXIES` (default loopback; read in `bootstrap/app.go` with `security.TrustedProxies`). Uploads need a same-origin request (`security.SameOrigin`) and pass daily quotas and a free-disk check; `support/pages` parses at most two PDFs at once and refuses PDFs with too many objects. The font is bundled (`@fontsource/instrument-sans`), so the CSP allows no third-party origins.
- **Migrations** are Go functions registered in order in `database/migrations/migrations.go`. Add new ones to `All`, and never edit a migration that has already shipped. Seeders (`database/seeders`) must stay idempotent and must never change or promote an existing account: the container runs `db:seed --force` on start when `RUN_SEEDERS=true` or `DEMO_MODE=true`. Demo data (`database/seeders/demo.go`) is seeded only in demo mode or outside production.
- **QR code:** the server builds each shop's order-page address from `APP_URL` (`orders.PublicURL`) and sends it to Settings as `order_url`; the QR never uses the browser's own address.
- **Frontend:** Inertia v3 + React 19 + **MUI v7** (not Tailwind, despite the framework default; Emotion inline styles are allowed by the CSP). Pages are in `resources/js/pages/{Orders,Staff,Admin}`. Shared props (`auth`, `status`, `name`) come from `share` in `bootstrap/app.go`, and TS types are in `resources/js/types`.

## Deployment

Docker Compose runs `db`, `app` (migrates on start; seeds only with `RUN_SEEDERS=true` or `DEMO_MODE=true`), `queue`, `scheduler` and `web` (nginx, 30 MB upload limit, its own limits on uploads and `/login`, and it overwrites `X-Forwarded-*`), plus a one-off `backup` service. `POSTGRES_PASSWORD` is required. The Go containers are read-only with no capabilities (they write only to the storage volume; `TMPDIR` points into it), and `queue`/`scheduler` health checks read heartbeat files the scheduler refreshes every minute (`support/heartbeat`). nginx and `app` share the `edge` network (`EDGE_SUBNET`), which `TRUSTED_PROXIES` includes. New env vars for the app or queue must be added to the `x-app-env` block in `docker-compose.yml`, or the containers won't see them. Phones reach the app at `DOCKER_APP_URL`, because production mode only answers the `APP_URL` host. `deploy/deploy.sh` deploys a binary build over SSH (see README).
