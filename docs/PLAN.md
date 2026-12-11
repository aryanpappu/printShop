# Chhapo: product and technical plan

This is the original product and technical plan, kept up to date where it describes how the app works today. The current list of what is done, next and planned is [FEATURES.md](FEATURES.md); the full, current route list is `go run . route:list`.

## Goals

- Let a customer send a print job to a nearby shop from their phone in under a minute, with no app and no account: scan the QR code, upload, choose options, see the price, done.
- Replace the shop's WhatsApp messages, emails and pen drives with one ordered queue, so jobs aren't lost or printed twice and the counter knows what to charge.
- Keep pricing exact and in the shop's hands: every rupee comes from the shop's own price list, and the server is the only place a total is decided.
- Stay cheap and simple to run: one Go binary, PostgreSQL, and a Docker Compose file that runs on a small VPS or a computer in the shop.

Non-goals for the MVP: online payment, customer accounts, delivery, and talking to printers directly.

## Customer features

- **Order page** at `/s/{shop}`, opened from the shop's QR code. Shows the shop's name, whether it's taking orders, and its prices.
- **Uploads**: PDF, JPG, PNG and WebP, up to 25 MB each. Each file is uploaded as soon as it's picked, and the page shows its page count.
- **Print options**: paper size (A4, A3, Legal) for the order; colour (B&W or colour), sides (single or double), copies (1 to 500) and binding (none, staple, spiral, hard) either for the whole order (`UNIFORM`) or per file (`PER_FILE`).
- **Photo sheet**: up to 12 photos laid out on one colour sheet, printed single sided; more photos use more sheets (up to 48 photos per order).
- **Live price** on the page, computed with the same rules as the server.
- **Name, phone (optional) and a note** for the shop.
- **Status page** at `/orders/{id}` with a short order code (5 characters, no look-alike letters) to read out at the counter. It polls every 5 seconds while the order is open.
- **Payment at the counter** (cash or the shop's own QR wallet).

## Shop owner and staff features

- **Sign in** at `/login` with email and password.
- **Queue** at `/staff`: the shop's open orders (Pending, Printing, Ready) with customer, code, options, total and files, plus orders collected or cancelled in the last 24 hours.
- **Status changes**: Pending → Printing → Ready → Collected, Cancel at any open step, and step back one stage when something was clicked by mistake.
- **Payment**: mark an order Paid or Unpaid.
- **Files**: download each file of an order for printing. Files are never public.
- **Settings** at `/staff/settings` (owner only): shop details, taking orders on/off, the full price list, binding prices, photo-sheet fee, and the shop's QR code to print and stick on the counter.

## Pricing model

All amounts are stored as integers in **paisa** (1 NPR = 100 paisa) and shown in NPR, so totals never pick up rounding errors.

- **Per page**: one rate per combination of paper size × colour × sides (3 × 2 × 2 = 12 rates per shop). A document line costs `pages × copies × rate`.
- **Binding**: a price per binding type, charged once per copy: `binding × copies`.
- **Photo sheet**: `sheets × (colour single-sided rate for the order's paper size + photo-sheet fee)`, with `sheets = ceil(photos / 12)`.
- **Order total** = sum of document lines + photo sheets.
- New shops start from a Kathmandu default price list (for example A4 B&W single sided Rs 2, A4 colour Rs 10, spiral binding Rs 40), which the owner edits.
- The browser shows an estimate, but **the server recalculates every line and the total** from the shop's current prices and the stored page counts when the order is placed. Prices sent by the client are ignored.

## Order lifecycle

```text
PENDING ──► PRINTING ──► READY ──► COLLECTED
   │  ▲         │  ▲        │
   │  └─────────┘  └────────┘      (one step back allowed)
   └──────────┴───────────┴──────► CANCELLED
```

- `PENDING`: placed by the customer, waiting at the shop.
- `PRINTING`: a staff member has started it.
- `READY`: printed, waiting for pickup. (Pending can jump straight to Ready for quick jobs.)
- `COLLECTED` and `CANCELLED` are final.
- Payment is tracked separately: `UNPAID` or `PAID`, method `COUNTER` for now.

## File handling

- **Two-step flow**: `POST /api/shops/{slug}/uploads` stores one file and returns its id, page count and kind. Placing the order then claims those uploads by id. Uploads are claimed inside a transaction with a row lock, only if they belong to the same shop and aren't attached to another order.
- **Type check** by the file's content, not its name: PDF → `document`, JPG/PNG/WebP → `photo`.
- **Page counting**: PDFs with pdfcpu in relaxed mode; password-protected or broken PDFs are rejected with a friendly message; more than 2,000 pages is refused. A photo counts as one page.
- **Size limit**: 25 MB per file, enforced by validation and by the route's request limit; nginx allows 30 MB bodies.
- **Storage**: the private `local` disk (`storage/app/private/uploads/{shop_id}/`), kept on a Docker volume. Staff download through an authorised handler; there's no public URL.
- **Retention**: `uploads:prune` runs hourly from the `scheduler` service. Uploads never claimed by an order are deleted after `UPLOAD_ORPHAN_HOURS` (24); the files of orders collected or cancelled more than `UPLOAD_RETENTION_DAYS` (7) ago are deleted and the upload is marked `purged_at`, while the order is kept.
- **Abuse limits**: uploads must come from the app's own pages; per-address and per-shop daily byte quotas; a free-disk floor; at most two PDFs parsed at once, and PDFs with more than 100,000 objects refused before parsing.

## QR code per shop

Each shop's QR code encodes its order page, `/s/{slug}`. The server builds that address from `APP_URL` (in Docker, `DOCKER_APP_URL`) and sends it to the Settings page, so the QR code is the same whichever address staff opened Settings from; a poster printed from `localhost` still works. The owner sees and prints it from Settings. In production Laravel answers only the host in `APP_URL`, so it must be the public or shop-LAN address that phones can reach, not `localhost`.

## Staff authentication and roles

- Session-based sign-in (database sessions, encrypted cookies, CSRF protection) using Laravel for Go's auth.
- Every staff user belongs to one shop (`users.shop_id`) and has a role: `owner` or `staff`. Platform admins (`users.super_admin`) may have no shop; they manage every shop at `/admin`.
- Every staff query is scoped to the signed-in user's shop (`models.StaffShop`), so an order id from another shop returns 404.
- Only owners can open and change Settings, Reports and the team (`ManageShopSettings`, `ViewReports`, `ManageTeam` abilities). Owners can't manage a platform admin who works at their shop.
- Owners add staff and co-owners, change roles, set new passwords and remove people at `/staff/team`; everyone edits their own account at `/staff/account`.
- The first admin is created with `admin:create <email>`. The seeder creates the demo shop and its owner and staff logins only in demo mode (`DEMO_MODE=true`) or outside production, and never changes an existing account.

## Data model

| Table | Key columns |
| --- | --- |
| `shops` | `slug` (unique, used in URLs), `name`, `address`, `phone`, `accepting_orders`, `collage_sheet_fee` |
| `users` | `name`, `email`, `password`, `shop_id` → shops (nullable for admins), `role` (`owner`, `staff`), `super_admin` |
| `price_rules` | `shop_id`, `paper_size`, `color_mode`, `sides`, `price_per_page`; unique per shop and combination; price from 0 to Rs 10,000 |
| `binding_prices` | `shop_id`, `binding` (`STAPLE`, `SPIRAL`, `HARD`), `price`; unique per shop and binding; price from 0 to Rs 10,000 |
| `orders` | UUID `id`, `shop_id`, `code` (unique per shop), customer name and phone, `paper_size`, `mode`, `note`, `status`, `payment_status`, `payment_method`, `collage_sheets`, `collage_paisa`, `total_paisa` (≥ 0), `ready_notified_at` (set when the "ready" text is queued, so it's sent once); indexed on (`shop_id`, `status`, `created_at`) |
| `uploads` | UUID `id`, `shop_id`, `order_id` (nullable until claimed), `original_name`, `path`, `content_type`, `size_bytes`, `page_count`, `kind`, `purged_at` (file deleted by retention) |
| `order_items` | `order_id`, `upload_id`, `kind` (`document`, `collage_photo`), `copies`, `color_mode`, `sides`, `binding`, `page_count`, `subtotal_paisa` |

Walk-in counter orders and the service catalogue add their own tables and columns; see `database/migrations`. Plus the framework's `sessions`, `cache`, `jobs` and `failed_jobs` tables. Deleting a shop cascades to its prices, users and orders; an upload that's part of an order can't be deleted.

## Routes and API

The main routes are below. The app has more (order history, team, account, reports, admin, counter orders, `/ready`); `go run . route:list` lists them all, and [FEATURES.md](FEATURES.md) describes each page.

| Method and path | Who | Purpose |
| --- | --- | --- |
| `GET /` | anyone | Home page |
| `GET /s/{shop}` | customer | Order page (QR target) |
| `POST /api/shops/{shop}/uploads` | customer | Upload one file; returns `201` with the upload, or `422` |
| `POST /s/{shop}/orders` | customer | Place an order from uploaded files |
| `GET /orders/{id}` | customer | Order status (UUID, unguessable) |
| `GET/POST /login`, `POST /staff/logout` | staff | Sign in and out |
| `GET /staff` | staff | Live queue |
| `PATCH /staff/orders/{id}` | staff | Change status or payment |
| `GET /staff/orders/{id}/files/{item}` | staff | Download a file |
| `GET/PUT /staff/settings` | owner | Prices, shop details, QR code |
| `GET /up` | ops | Health check |

## Security notes

- Server-side price calculation; the client's totals are never trusted.
- Uploads: content-type sniffing, extension allow list, 25 MB limit, page cap, 40 uploads per minute per client, same-origin only, daily byte quotas, files stored outside `public/` and downloaded only through an authorised, shop-scoped handler under a cleaned file name.
- Uploads can only be claimed by an order in the same shop, once.
- Order pages use UUIDs; staff routes are shop-scoped and owner actions are checked by an ability.
- Production runs with `APP_DEBUG=false`, answers only the `APP_URL` host, trusts `X-Forwarded-*` only from `TRUSTED_PROXIES` (loopback by default; the Docker stack adds nginx's own network, and nginx overwrites those headers), and sends a nonce-based CSP, `X-Frame-Options` and `X-Content-Type-Options`.
- Order placement and sign-ins are rate limited per address (and per email for sign-ins), in the app and again in nginx.
- The containers run as a non-root user on a read-only filesystem with no capabilities; secrets (`APP_KEY`, database password) come from the environment, never from the image or the repository. Production refuses default or empty seed passwords.

## Roadmap

The up-to-date list of what is done, next and planned is in [FEATURES.md](FEATURES.md). The phases below are the original plan.

### MVP (done)

Customer order page with uploads, page counting, options, photo sheet and live price; server-side pricing; order status page; staff sign-in, queue, status and payment updates, file downloads; owner settings with price list and QR code; Docker Compose deployment.

### v1.1

- Online payment with **eSewa** and **Khalti** (pay on order or at pickup), with webhook verification and `payment_method` recorded.
- **SMS** when an order is ready (Sparrow SMS or Telnyx), queued through the worker: done. Push notifications are still open.
- **Live updates** through broadcasting (Reverb WebSockets) instead of polling, for both the queue and the status page.
- **Page ranges** per file (for example "1-5, 8").
- **DOCX/PPTX → PDF** conversion with LibreOffice in a queued job, then page counting as usual.
- **Orphan-upload cleanup**: done (`uploads:prune`, see File handling).
- **S3-compatible storage** for uploads, so the app can run on more than one server.
- Staff management: done (`/staff/team`).

### v2

- **Multi-shop self sign-up** with onboarding, a public shop directory and per-shop subdomains.
- **Analytics** for owners: orders, pages and revenue by day, busiest hours, popular options.
- **Printer integration**: send jobs straight to a network printer or a small print agent in the shop, with printer status.
- Customer history by phone number and repeat orders.
