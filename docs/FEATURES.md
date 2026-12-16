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
| Order page in the order customers think: add files first, then print settings, photo sheet, then details | Done |
| Only the paper, colour, sides and binding options the shop prices are shown | Done |
| Upload progress for each file, Retry after a failed upload, large phone photos shrunk in the browser | Done |
| File type and size checked before upload, with clear messages when a file is too big or the shop is busy | Done |
| Copies stepper (+/−) and the price shown on each file | Done |
| The send bar says why sending is disabled ("Add a file to continue", "Enter your name") | Done |
| Nepali mobile number checked on the form, with "We'll text you when it's ready" | Done |
| Status page shows the place in the queue, the shop's phone (tap to call) and address | Done |
| Status page "Save this link" card with Copy and Share | Done |
| Every error the server returns is shown, beside the right file where it belongs | Done |
| Page ranges per file (for example "1-5, 8"), priced by the pages printed | Done |
| Word and PowerPoint files (.docx, .pptx, .doc, .ppt, .odt, .odp), converted to PDF with LibreOffice | Done |
| First-page thumbnails of every file | Done |
| PP-size (35×45 mm) photo sheets, 8 or 16 on A4, with a print-ready PDF for staff | Done |
| Shop hours, closures and map link; "Closed now, printed when the shop opens" notice | Done |
| Student checkbox and bulk discounts shown on the order | Done |
| Order history by phone number and quick reorder | Planned |
| Nepali language (नेपाली) with an English switch: customer pages open in Nepali, staff pages in English, choice remembered (`?lang=en|ne`) | Done |
| Amounts as रु. with optional Nepali digits; Nepali BS month names | Done |
| Server messages, receipts and the ready SMS in the customer's language | Done |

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
| Counter (walk-in) orders: services and files, cash paid now, straight to New, Ready or Collected | Done |
| New-order sound, browser notification and open count in the tab title, with a mute switch | Done |
| Bottom navigation and big action buttons on phones | Done |
| Keyboard shortcuts on the queue (N, /, arrows, Enter, D, ?) | Done |
| Download all of an order's files as one ZIP | Done |
| Send on WhatsApp or Viber with a prefilled message | Done |
| Queue says when it is showing only the oldest 200 open orders | Done |
| Instant queue updates over WebSockets instead of polling | Planned |
| Print straight to a network printer from the queue | Planned |

## Shop owners

| Feature | Status |
|---|---|
| Price list per page by paper size, colour and sides; binding prices; photo sheet fee | Done |
| Shop details and an on/off switch for online orders | Done |
| Printable QR poster for the counter, with the link built from the app's own address | Done |
| Service catalogue: photocopy, scan, lamination, binding, PP photos, form filling and your own, each with a unit and price | Done |
| Team page: add staff or owners, change roles, reset passwords, remove members (a shop always keeps one owner) | Done |
| Reports: orders, collected, cancelled, revenue and unpaid amounts by day, pages printed by size and colour | Done |
| CSV export of reports | Done |
| Busiest hours, weekdays and popular options in reports | Done |
| Discounts for bulk orders and student pricing | Done |
| Expenses and profit in reports and CSV | Done |
| Opening hours, closures and map link in Settings | Done |
| Udharo (credit) accounts with ledger balance, limits and printable BS monthly statements | Done |
| Bikram Sambat dates beside AD on receipts, orders and reports, with a BS month picker | Done |
| Activity log of staff actions | Done |

## Platform admin and multi-shop

| Feature | Status |
|---|---|
| Many shops on one installation, each with its own slug, prices, staff and queue | Done |
| Strict shop scoping: staff only ever see their own shop's orders and files | Done |
| Platform admin area (`/admin`): list shops with order and member counts | Done |
| Admin creates a shop together with its first owner | Done |
| Admin switches a shop's online orders on or off | Done |
| Admin account seeded from environment variables, never promoting an existing account | Done |
| `admin:create` command to add or promote an admin on purpose | Done |
| Shop directory on the home page only when switched on (`SHOP_DIRECTORY`) | Done |
| Shop self sign-up (`SIGNUP_ENABLED`), approved by a platform admin | Done |
| Monthly fee for self-signed-up shops | Planned |
| Custom subdomain per shop | Planned |

## Pricing

| Feature | Status |
|---|---|
| All amounts stored in paisa (no rounding errors), shown in NPR | Done |
| Server recalculates every total; the browser estimate is never trusted | Done |
| Orders that use an option the shop no longer prices are refused with a clear message | Done |
| Each order keeps the totals it was placed at, even after prices change | Done |
| Price caps and overflow-checked totals; prices locked while an order is placed | Done |
| Optional VAT 13% line on receipts | Done |

## Payments

| Feature | Status |
|---|---|
| Pay at the counter, staff mark the order paid | Done |
| Shop's own Fonepay/bank QR on the order, "I've paid", staff confirm | Done |
| eSewa (ePay v2) with signature and status check, sandbox until live keys are set | Done |
| Khalti (KPG-2) with lookup check, test mode until live keys are set | Done |
| Printable receipt (58 mm, 80 mm, A4) with PAN/VAT, fiscal-year bill numbers and BS dates | Done |
| Per-shop wallet merchant keys | Planned |

## Notifications

| Feature | Status |
|---|---|
| SMS to the customer when an order is ready, sent through the queue worker (Telnyx, logs only by default) | Done |
| Failures are logged and never block the status change | Done |
| Sparrow SMS sender (`SMS_SENDER=sparrow`) | Done |
| Ready text sent only once per order, and only to +977 numbers unless allowed | Done |
| Email notifications | Planned |

## Files and storage

| Feature | Status |
|---|---|
| Type checks on every upload: real PDF parsing and image decoding, size and megapixel limits | Done |
| Unclaimed uploads deleted after 24 hours | Done |
| Files of collected or cancelled orders deleted after 7 days (configurable); the order record stays | Done |
| Friendly "file removed" answer for purged files | Done |
| At most 2 PDFs parsed at once and oversized PDFs refused before parsing | Done |
| Daily upload quotas per address and per shop (staff counter uploads count only against the shop); uploads paused when the disk is nearly full | Done |
| Downloads named with the file's real type, never the uploaded extension | Done |
| Staff can attach files to counter orders while online orders are switched off (`POST /staff/uploads`) | Done |
| S3-compatible storage by `FILESYSTEM_DISK` | Done |

## Security

| Feature | Status |
|---|---|
| CSRF protection on web forms | Done |
| Content-Security-Policy with per-request nonces, frame protection, nosniff, Referrer-Policy, Permissions-Policy | Done |
| HSTS when served over HTTPS | Done |
| Rate limits on login, uploads, order placement, team and password changes | Done |
| Passwords hashed with bcrypt; password change signs the member out elsewhere | Done |
| Owner-only and admin-only policies on every sensitive page | Done |
| No customer names or phone numbers in logs; order links and query strings left out of nginx logs | Done |
| Forwarded headers trusted only from known proxies (`TRUSTED_PROXIES`) | Done |
| Uploads only from the app's own pages; API cross-origin access only from `APP_URL` | Done |
| Sign-in limits per email and per address | Done |
| Co-owners can't change a platform admin's account | Done |
| Fonts bundled with the app; no third-party requests | Done |
| Two-step sign-in (authenticator app) with recovery codes | Done |
| Activity log with anonymised addresses, pruned after a year | Done |

## Deployment and operations

| Feature | Status |
|---|---|
| Docker Compose stack: Postgres, app, queue worker, scheduler, nginx | Done |
| Multi-stage Docker image, non-root, static Go binary | Done |
| Migrations on start; seeding only when asked (`RUN_SEEDERS`) or in demo mode | Done |
| Demo mode: demo logins on the sign-in page, demo orders and history, nightly `demo:reset` | Done |
| Read-only containers with no extra capabilities | Done |
| Queue and scheduler health checks by heartbeat | Done |
| Deploy script driven by env (`deploy/deploy.sh`) | Done |
| Backup cron steps in the README | Done |
| Health check (`/up`) and readiness check with a database ping (`/ready`) | Done |
| JSON logs with rotation; request IDs in nginx logs | Done |
| Long-lived caching and gzip for built assets | Done |
| Postgres backup and restore script with retention | Done |
| GitHub Actions CI: lint, gofmt, type check, build, Go tests with Postgres, Docker build and a smoke test of the image | Done |
| HTTPS and proxy guide in the README | Done |
| Error tracking: OpenTelemetry settings passed through, with Sentry steps in the README | Done |
| Installable app for staff and customers, with an offline page | Done |
| Offline counter orders | Planned |

## Quality

| Feature | Status |
|---|---|
| 344 Go feature and unit tests covering payments, receipts, credit accounts, file conversion, page ranges, discounts, two-step sign-in, the activity log, uploads and their limits, orders, pricing, queue, counter orders, services, settings, team, admin, reports, demo mode, proxies, notifications, cleanup and security | Done |
| Browser end-to-end tests (Playwright, phone and desktop) of the customer, staff, counter and owner flows, in CI | Done |
