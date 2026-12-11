# Chhapo features

Everything Chhapo does today and what is planned, by area. Status:

- **Done**: built, tested and on `main`.
- **Next**: the next things being built.
- **Planned**: agreed for later.

The product and technical plan is in [PLAN.md](PLAN.md).

## Customers (no account needed)

| Feature | Status |
|---|---|
| Open a shop's order page by scanning its QR code (`/s/{shop}`) | Done |
| Upload PDF, JPG, PNG and WebP files up to 25 MB, several at once | Done |
| Automatic page count for PDFs; photos count as one page | Done |
| Paper size A4 (default), A3 or Legal | Done |
| Black & white or full colour, single or double sided, copies, binding (staple, spiral, hard) | Done |
| "Same for every file" or "choose per file" settings | Done |
| Photo sheet: up to 12 photos on one colour sheet | Done |
| Live price estimate in NPR before sending | Done |
| Note to the shop (for example "pages 1 to 5 only") | Done |
| Order code and status page that refreshes itself (Received, Printing, Ready, Collected) | Done |
| SMS when the order is ready to collect (Nepali mobile numbers) | Done |
| Mobile-first MUI interface | Done |
| Hide paper, colour or binding options the shop doesn't price | Next |
| Page ranges per file (for example "1-5, 8") | Next |
| Word and PowerPoint files, converted to PDF on the server | Planned |
| Order history by phone number and quick reorder | Planned |
| Nepali language interface | Planned |

## Shop staff

| Feature | Status |
|---|---|
| Email and password login with rate limiting | Done |
| Live print queue in three columns: New, Printing, Ready (refreshes every 5 seconds) | Done |
| Move orders Pending → Printing → Ready → Collected, or cancel with a confirm dialog | Done |
| Mark orders paid at the counter | Done |
| Download each file and photo | Done |
| Order history with search by code, name or phone, and filters by status and date | Done |
| Order detail page with the same actions as the queue | Done |
| Account page: change own name, email and password | Done |
| Instant queue updates over WebSockets instead of polling | Planned |
| Sound or browser notification when a new order arrives | Next |
| Print straight to a network printer from the queue | Planned |

## Shop owners

| Feature | Status |
|---|---|
| Price list per page by paper size, colour and sides; binding prices; photo sheet fee | Done |
| Shop details and an on/off switch for online orders | Done |
| Printable QR poster for the counter | Done |
| Team page: add staff or owners, change roles, reset passwords, remove members (a shop always keeps one owner) | Done |
| Reports: orders, collected, cancelled, revenue and unpaid amounts by day, pages printed by size and colour | Done |
| CSV export of reports | Done |
| Busiest hours and popular options in reports | Planned |
| Discounts for bulk orders and student pricing | Planned |

## Platform admin and multi-shop

| Feature | Status |
|---|---|
| Many shops on one installation, each with its own slug, prices, staff and queue | Done |
| Strict shop scoping: staff only ever see their own shop's orders and files | Done |
| Platform admin area (`/admin`): list shops with order and member counts | Done |
| Admin creates a shop together with its first owner | Done |
| Admin switches a shop's online orders on or off | Done |
| Admin account seeded from environment variables | Done |
| Shop self sign-up with onboarding | Planned |
| Custom subdomain per shop | Planned |

## Pricing

| Feature | Status |
|---|---|
| All amounts stored in paisa (no rounding errors), shown in NPR | Done |
| Server recalculates every total; the browser estimate is never trusted | Done |
| Orders that use an option the shop no longer prices are refused with a clear message | Done |
| Each order keeps the totals it was placed at, even after prices change | Done |
| Tax/VAT line on receipts | Planned |

## Payments

| Feature | Status |
|---|---|
| Pay at the counter, staff mark the order paid | Done |
| eSewa online payment with server-side verification | Planned |
| Khalti online payment with server-side verification | Planned |
| Printable or downloadable receipt | Planned |

## Notifications

| Feature | Status |
|---|---|
| SMS to the customer when an order is ready, sent through the queue worker (Telnyx, logs only by default) | Done |
| Failures are logged and never block the status change | Done |
| Local SMS gateway for Nepal (for example Sparrow SMS) | Planned |
| Email or WhatsApp notifications | Planned |

## Files and storage

| Feature | Status |
|---|---|
| Type checks on every upload: real PDF parsing and image decoding, size and megapixel limits | Done |
| Unclaimed uploads deleted after 24 hours | Done |
| Files of collected or cancelled orders deleted after 7 days (configurable); the order record stays | Done |
| Friendly "file removed" answer for purged files | Done |
| S3-compatible storage so the app can run on more than one server | Planned |

## Security

| Feature | Status |
|---|---|
| CSRF protection on web forms | Done |
| Content-Security-Policy with per-request nonces, frame protection, nosniff, Referrer-Policy, Permissions-Policy | Done |
| HSTS when served over HTTPS | Done |
| Rate limits on login, uploads, order placement, team and password changes | Done |
| Passwords hashed with bcrypt; password change signs the member out elsewhere | Done |
| Owner-only and admin-only policies on every sensitive page | Done |
| No customer names or phone numbers in logs | Done |
| Two-factor login for owners and admins | Planned |
| Audit log of staff actions | Planned |

## Deployment and operations

| Feature | Status |
|---|---|
| Docker Compose stack: Postgres, app, queue worker, scheduler, nginx | Done |
| Multi-stage Docker image, non-root, static Go binary | Done |
| Migrations and idempotent seeding on start | Done |
| Health check (`/up`) and readiness check with a database ping (`/ready`) | Done |
| JSON logs with rotation; request IDs in nginx logs | Done |
| Long-lived caching and gzip for built assets | Done |
| Postgres backup and restore script with retention | Done |
| GitHub Actions CI: lint, type check, build, Go tests with Postgres, Docker build | Done |
| HTTPS setup guide (Caddy or Let's Encrypt in front of nginx) | Next |
| Error tracking (OpenTelemetry/Sentry) switched on | Planned |

## Quality

| Feature | Status |
|---|---|
| 112 Go feature and unit tests covering uploads, orders, pricing, queue, settings, team, admin, reports, notifications, cleanup and security | Done |
| Browser end-to-end tests of the customer and staff flows | Next |
