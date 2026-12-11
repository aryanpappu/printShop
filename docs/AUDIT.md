# Chhapo audit: gaps, UI improvements and what Nepali photocopy shops need

Audit date: 2026-12-11. Based on the live demo (https://photocopy.mishra.eu.org) viewed at phone size (390 px) and desktop size (1280 px), the code on `main` (`56574dc`), and [FEATURES.md](FEATURES.md). Items marked *not checked* weren't looked at in this audit and need a look before work starts.

Priorities:

- **P1:** needed before showing it to a real shop, or before a shop would pay for it.
- **P2:** makes a shop choose Chhapo over WhatsApp and pen drives.
- **P3:** later, or for selling Chhapo to many shops.

## 1. What already works well

- The customer flow is complete: QR → upload → options → price → order code → status page → SMS when it's ready.
- Pricing is safe. Amounts are in paisa, the server recalculates every total, and each order keeps the prices it was placed at.
- Staff side: three-column queue, order history and search, team roles, reports with CSV export.
- Security and operations are already better than most small apps: CSP, rate limits, uploads checked by their bytes, automatic file deletion, backups script, CI.
- The UI looks calm and clean (teal MUI theme, large touch targets on the customer page).

## 2. UI and UX findings

### Customer order page (`/s/{shop}`)

| # | Finding | Suggestion | Priority | Status |
|---|---|---|---|---|
| U1 | The page asks for paper size and print settings (steps 1–2) before the files (step 3). Customers arrive wanting to send a file first, and the settings mean little before they see their file list. | Make "Add files" step 1, then the settings, then the photo sheet and the customer's details. | P1 | Done |
| U2 | The bottom bar shows "Rs 0" and a greyed "Send to shop" without saying why it's disabled. | Show the reason in the bar: "Add a file to continue", then "Enter your name". | P1 | Done |
| U3 | Everything is in English (`<html lang="en">`). Many customers, and most shop staff, are more at ease in Nepali. | Nepali/English switch, Nepali by default for customers (see N1). | P1 | Done |
| U4 | The phone field accepts any digits, but SMS is only sent to 10-digit Nepali mobiles (98/97…). A customer who types a landline or a typo gets no text and isn't told. | Check the number on the form ("98XXXXXXXX"), and say "We'll text you when it's ready" beside the field. | P2 | Done |
| U5 | "Copies" is a plain number field. On phones, +/− steppers are easier. | Stepper buttons, and the per-file price shown next to each file. | P2 | Done |
| U6 | Upload progress, retry after a failed upload on a weak mobile connection, and large photos *not checked*. | Show progress for each file, a retry button, and shrink photos in the browser before upload (most phone photos are 3–8 MB). | P2 | Done |
| U7 | No preview. Customers can't check they picked the right file or see how many pages it has before sending. | Thumbnail of the first page for each file, with its page count. | P3 | Done |

### Order status page (`/orders/{id}`)

| # | Finding | Suggestion | Priority | Status |
|---|---|---|---|---|
| U8 | Shows the status, but not how long the wait is. | Show the place in the queue ("3 orders before yours"), and an estimated ready time once the shop sets an average time per order. | P2 | Done |
| U9 | No way to contact the shop or find it. | Shop phone (tap to call), opening hours and a map link. | P2 | Done |
| U10 | Customers lose the link after closing the tab. | Tell them to save it or keep the SMS. Later, show order history by phone number (already planned). | P3 | Done |

### Staff screens

| # | Finding | Suggestion | Priority | Status |
|---|---|---|---|---|
| U11 | The demo queue is empty ("Nothing here" in all columns), so the demo shows nothing of the product's value. | Demo data: seed about 10 orders across New, Printing and Ready, plus a few weeks of history so Reports has charts. Reset it nightly (see O2). | P1 | Done |
| U12 | No sound or alert for a new order (already "Next" in FEATURES.md). At a busy counter, staff won't watch the screen. | A sound plus a browser notification, and the new order's count in the tab title: "(2) Print queue". | P1 | Done |
| U13 | Staff usually work from a phone or a cheap tablet at the counter. The staff screens at phone size, and the 7-item top menu on small screens, are *not checked*. | Check them at 390 px. Use a bottom navigation bar on phones and big buttons for "Start printing" and "Ready". | P1 | Done |
| U14 | Desktop staff can't drive the queue from the keyboard. | Keyboard shortcuts: open the next order, download all files as a ZIP, mark it ready. | P3 | Done |
| U15 | Each file is downloaded one at a time. | "Download all" as a ZIP for each order. | P2 | Done |

## 3. What Nepali photocopy shops need (missing features)

These come from how a typical Nepali photocopy/xerox shop near a campus, government office or bazaar works. Most of its income is **walk-in work**, not online orders.

| # | Feature | Why it matters in Nepal | How to build it | Priority | Status |
|---|---|---|---|---|---|
| N1 | **Nepali language** (नेपाली), रु. amounts, optional Nepali numerals | Customers and staff read Nepali first. Most competing tools are English-only. | Translation files for the React pages and a language switch. The server only sends codes, so most strings are in the frontend. | P1 | Done (EN/नेपाली switch) |
| N2 | **Walk-in / counter orders** | Most jobs arrive by pen drive, Viber/WhatsApp, or a paper to xerox. If only QR orders go into Chhapo, reports and income are wrong. | "New order" button on the queue: staff pick a service, enter pages and copies, optionally attach files, and take cash. The same order model with `source = counter`. | P1 | Done |
| N3 | **Fonepay / NepalQR payment** | Almost every shop already has a Fonepay QR sticker. It costs nothing to integrate and customers already use it. | First step: the owner uploads the shop's Fonepay QR image. The order and status pages show it with the amount, the customer taps "I've paid", and staff check their phone and mark it paid. eSewa/Khalti API checks come later. | P1 | Done (shop QR, "I've paid", staff confirm) |
| N4 | **Services beyond printing** | Photocopy of a paper (no file), scanning to PDF or email, lamination, spiral binding of loose pages, PP-size photos, citizenship (नागरिकता) front and back copied onto one A4, and online form filling (Lok Sewa, passport, DV) are daily jobs. | A **service catalogue** in Settings: name, unit (page, piece, set) and price. Orders can hold service lines as well as file lines. | P1 | Done |
| N5 | **PP-size / passport photo sheet** | The most common photo job: 35×45 mm photos, 8–16 on one sheet, for forms. | Add a "PP size" layout to the photo sheet (fixed size, number of copies) beside the free 12-photo layout. | P2 | Done |
| N6 | **Word and PowerPoint files** | Students mostly send `.docx` and `.pptx`, not PDF. Today they must be converted somewhere else first. | Convert to PDF on the server with LibreOffice headless in the queue worker, then count pages as usual. Already "Planned", but in Nepal it should be P1. | P1 | Done |
| N7 | **Page ranges** ("1-5, 8") | Students print one chapter of a long PDF. | Already "Next". | P1 | Done |
| N8 | **Udharo / credit accounts (खाता)** | Offices, schools and regular customers pay monthly. Shops keep this in a notebook today. | Customer accounts with a balance: orders can go "on account", payments reduce the balance, and there's a monthly statement. | P2 | Done |
| N9 | **Bikram Sambat (BS) dates** | Bills, reports and staff all think in BS (२०८३ मंसिर). | Show the BS date beside the AD date on receipts and reports, and offer BS date ranges in reports. | P2 | Done |
| N10 | **Bill / receipt with PAN or VAT** | Offices and institutions ask for a bill showing the shop's PAN/VAT number. | Printable receipt (thermal 58/80 mm and A4) with shop name, PAN/VAT, a running bill number and BS date. VAT line optional (already "Planned"). Check the IRD rules before calling it a tax invoice. | P2 | Done (receipt, not a tax invoice; check IRD rules) |
| N11 | **Local SMS gateway** (Sparrow SMS, Aakash SMS) | Telnyx to NTC/Ncell is expensive and unreliable. Local gateways are cheap and deliver well. | Add a `sparrow` sender beside `telnyx` in `notifications/`, chosen by `SMS_SENDER`. | P2 | Done |
| N12 | **Viber / WhatsApp link instead of SMS** | Free for the shop, and customers already use them. | A "Send on Viber/WhatsApp" button on the order page that opens a prefilled message to the customer's number (no API cost). | P2 | Done |
| N13 | **Student and bulk discounts** | Campus shops give students lower rates and give discounts on bulk jobs. | Tiered price per page (for example over 100 pages) and a "student" checkbox, applied on the server. Already "Planned". | P3 | Done |
| N14 | **Shop hours and holidays** | Customers order at night or on Saturday and expect it ready. Shops close for Dashain and Tihar. | Opening hours in Settings. Outside them, the order page says when the order will be printed. | P2 | Done |
| N15 | **Expenses and simple profit** | Owners want to know whether paper, toner and rent are covered. | Record expenses (paper reams, toner, electricity). Reports show income minus expenses. | P3 | Done |
| N16 | **Works on bad internet** | Load-shedding is rare now, but shop internet still drops. Staff must keep working. | An installable app (PWA) for staff. Counter orders saved offline and sent when the connection is back. | P3 | Partly: installable app and offline page; offline counter orders later |
| N17 | **Shop self sign-up and subscription** | Needed to sell Chhapo to many shops, not one by one. | Already "Planned". Add a free trial and a monthly fee paid by Fonepay or eSewa. | P3 | Partly: sign-up with admin approval; monthly fee later |

## 4. Demo server and operations

| # | Finding | Suggestion | Priority | Status |
|---|---|---|---|---|
| O1 | photocopy.mishra.eu.org has **no database backup** yet. | A cron job with `pg_dump` into `/srv/chhapo/backups`, kept 14 days, like hajiri. | P1 | Done in the repo (backup script and cron steps in README); adding the cron on the server is yours |
| O2 | No **nightly demo reset**. Visitors' test orders and uploads pile up, and anyone can change the demo owner's password. | A `demo:reset` command (like pharmacy's) that reseeds the demo shop, demo orders and logins, run by cron at 02:00 Nepal time. Block password and email changes for demo logins when `DEMO_MODE=true`. | P1 | Done (`demo:reset`, runs nightly when `DEMO_MODE=true`) |
| O3 | Demo logins aren't shown on the login page. | When `DEMO_MODE=true`, show "Demo: owner@chhapo.test / password" and a one-tap sign-in for the owner and staff demo accounts. | P2 | Done |
| O4 | No **browser end-to-end tests** (already "Next"). The order page is the riskiest part (uploads, per-file options, price). | Playwright tests for placing an order from a phone and for staff moving it through the queue. | P2 | Done (Playwright in CI, `e2e/`) |
| O5 | Deploying needs manual steps (build on the Mac, copy over, restart). | A `deploy/mumbai/deploy.sh` like hajiri's: build the frontend and arm64 binary, copy them, migrate, restart, check `/ready`. | P2 | Done (`deploy/deploy.sh`, set by env) |
| O6 | The Mac has Node 20, but `package.json` needs 22.18+ or 24.11+. The build worked anyway. | Install Node 22 or 24 on the Mac, or build the frontend on a server. | P3 | Open (on your Mac) |
| O7 | No error tracking (already "Planned"). | Turn on the OpenTelemetry exporter to a free Sentry project. | Done (README steps; turning it on is yours) |

## 5. Suggested order of work

1. **Make the demo convincing:** O1, O2, U11, O3. It's mostly seeding and cron, and every later demo benefits.
2. **Make it usable at a real counter:** N2 (walk-in orders), N4 (services), N3 (Fonepay QR), U12 (new-order sound), U13 (staff screens on phones).
3. **Customer flow:** U1 and U2 (upload first, clear "why can't I send"), N6 (Word/PPT), N7 (page ranges), N1 (Nepali).
4. **Running the business:** N10 (receipts with PAN), N9 (BS dates), N8 (udharo), N11 or N12 (cheaper notifications), U8 and U9 (status page).
5. **Selling to many shops:** N17, N13, N15, N16.

## 6. Code, security and operations audit

Audit date: 2026-12-11, on `main` at `3c84bbf`. Found by reading the code and the framework source, and, where a finding says *confirmed*, by running the production binary (`APP_ENV=production`) against a scratch database and sending real requests. 52 findings: 0 Critical, 5 High, 14 Medium, 33 Low. Status shows whether each one is fixed on `main`.

Severity: **Critical** = exploitable now with serious impact; **High** = serious and exploitable under realistic conditions; **Medium** = a real bug or weakness with limited impact; **Low** = hardening, polish or docs.

**Browser check:** not run in this audit. The sandbox it ran in blocks downloading a browser, so the screens were checked from the code only. A Playwright suite running in GitHub Actions covers this instead (see O4 in section 4).

### Security

| ID | Severity | Location | Finding | Suggested fix | Status |
|---|---|---|---|---|---|
| S1 | High | `support/pages/pages.go:56-67`, `handlers/uploads/uploads.go:45`, `docker-compose.yml:101` | Anonymous memory exhaustion. *Confirmed:* one crafted 23 MB PDF (400,000 tiny objects) made the app peak at 321 MB RSS and 3.8 s CPU while pdfcpu counted pages. Three at once peaked near 1 GB. The `app` container is capped at 512 MB, so two or three uploads from anyone get it OOM-killed. | Limit how many PDFs are parsed at once (a semaphore of 1–2). Reject PDFs whose xref has more than a sane number of objects before parsing. Set `GOMEMLIMIT`. Add `limit_conn` on the upload path in nginx. Longer term, count pages in a queued job or a subprocess with its own memory limit. | Fixed |
| S2 | High | `bootstrap/app.go:37`, `docker/nginx.conf:46,75` | Every rate limit can be bypassed with a spoofed `X-Forwarded-For`. The app trusts all private ranges (10/8, 172.16/12, 192.168/16), and nginx *appends* to whatever the client sent (`$proxy_add_x_forwarded_for`). A phone on the shop Wi-Fi has a private IP, so the app skips it as a "proxy" and uses the address the client wrote. *Confirmed:* after the upload limit returned 429, `X-Forwarded-For: 1.2.3.x, 192.168.1.5` got a fresh bucket each time. This affects the login (5/min), order (10/min) and upload (60/min) limits. | In nginx, use `proxy_set_header X-Forwarded-For $remote_addr;` (or the `real_ip` module with an explicit `set_real_ip_from`). In the app, trust only the nginx container's network or address, not every RFC 1918 range. | Fixed |
| S3 | High | `database/seeders/seeders.go:34-42`, `docker-compose.yml:48-49,91`, `docker/entrypoint.sh:133-136` | A known login is recreated on every container start. `db:seed --force` runs at each start (`RUN_SEEDERS` defaults to true) and does `FirstOrCreate` by email with password `password`. *Confirmed:* after the owner changed their email, re-seeding brought back `owner@chhapo.test` / `password` as an **owner** of the demo shop. Anyone can then read customers' names, phones and files and change the team. The demo shop is also listed on the public home page. | Seed demo data only when `DEMO_MODE=true` or outside production. Create the owner only together with a newly created shop. Refuse to start in production with `SEED_OWNER_PASSWORD` empty or equal to `password`. Default `RUN_SEEDERS` to false. | Fixed |
| S4 | High | `models/accounts.go:19-33`, `handlers/memberpasswords/memberpasswords.go:27`, `handlers/team/team.go:96-138` | A shop owner can take over a platform admin who also works at their shop. `ManageMember` never checks `member.SuperAdmin`, so a co-owner can reset that person's password, demote them or remove them. *Confirmed:* a co-owner reset the password of an owner who was also `super_admin`, logged in as them, and `/admin` answered 200. The README supports admins who belong to a shop, and a test covers that case. | In `ManageMember`, deny (as not found) when `member.SuperAdmin && !user.SuperAdmin`. Add tests. | Fixed |
| S5 | High | `database/seeders/admin.go:29-35` | The seeder makes an existing account a platform admin without checking who created it. Any shop owner can add a team member with the email that will be used for `SEED_ADMIN_EMAIL` (or one the admin has moved away from), with a password the owner chooses. On the next container start, that account becomes `super_admin`. *Confirmed:* a staff account an owner created became admin after the seeder ran, and logged in to `/admin`. | Only create the admin when no account has that email, and fail loudly otherwise. Or provide an explicit `admin:create` / `admin:promote` command run by the operator instead of seeding on every start. | Fixed |
| S6 | Medium | `routes/api.go:16-19`, framework default `HandleCORS` (opens `api/*` to every origin) | Storage can be filled anonymously. Uploads need no session and allow 60 × 25 MB = 1.5 GB a minute per IP, unlimited with S2. Orphan files are kept for 24 h. CORS is open on `/api/*`, so any website can make its visitors' browsers upload to any shop from many IPs. There is no per-shop quota and no free-disk check. | Add a per-IP and per-shop daily byte quota. Lower the upload rate. Shorten orphan TTL for files never seen on an order page. Limit CORS to the app's own origin (`m.Replace(middleware.HandleCORS{AllowedOrigins: ...})`). Refuse uploads when free disk space is low. | Fixed (a shorter clean-up for files never put on an order is still open) |
| S7 | Medium | `handlers/orderfiles/orderfiles.go:32`, `handlers/uploads/uploads.go:57` | Staff download a file under whatever name the customer sent. Only the content is checked. *Confirmed:* a real PDF named `invoice.pdf.bat` was accepted, and the download uses that name. On the counter PC, a PDF/batch or PDF/HTML polyglot saved as `.bat`, `.cmd` or `.html` runs or renders when double-clicked. | Build the download name from a sanitised base name plus the extension of the detected type (`.pdf`, `.jpg`, `.png`, `.webp`). | Fixed |
| S8 | Medium | `handlers/sessions/sessions.go:40-45` | The login throttle key is `email|IP` only, so password spraying across many emails from one IP is unlimited. `rate.Check` and then `rate.Hit` aren't atomic, so parallel guesses go past 5. | Add a per-IP limit across all emails. Use the atomic `rate.Attempt` (as `ThrottleOrders` does). | Fixed |
| S9 | Medium | `docker/nginx.conf:76`, `docker-compose.yml:20-61`, `README.md:119,164` | Behind the HTTPS front end the README recommends (Caddy, Cloudflare, a load balancer), nginx overwrites `X-Forwarded-Proto` with its own `$scheme` (`http`). *Confirmed* with `APP_URL=https://…`: login redirects to `http://…/staff`, and the session and XSRF cookies have no `Secure` flag. The documented fallback, `SESSION_SECURE_COOKIE=true`, isn't passed through `x-app-env`, so it has no effect in Docker. | Forward the upstream proto (`map $http_x_forwarded_proto $proto { default $http_x_forwarded_proto; "" $scheme; }`). Add `SESSION_SECURE_COOKIE` to `x-app-env`. Document both. | Fixed |
| S10 | Medium | `handlers/queue/queue.go:28-35` | The queue shows only the **oldest** 200 open orders. Spam orders (anonymous, 60 an hour per IP, unlimited with S2) push new real orders out of view, and staff aren't told that some are hidden. | Show a count and say that the list is cut off. Page the list or put newest first per column. Give owners a way to cancel spam in bulk. | Fixed |
| S11 | Low | `notifications/order_ready.go:47` | Any number starting with `+` is texted, so a customer can make the shop pay for international SMS (SMS pumping) when staff mark the order ready. | Accept only `+977` unless the shop opts in. | Fixed |
| S12 | Low | `handlers/home/home.go:12` | The public home page lists every shop, paused ones included, with the full record (`id`, address, phone, fee, timestamps). | Make the directory opt-in, and send only slug and name. | Fixed |
| S13 | Low | `handlers/team/team.go:30` | When an owner adds a member, "Someone already has an account with this email" tells them an email exists somewhere on the platform. That goes against the intent stated in `ManageMember`. | Use a neutral message, or scope the check per shop. | Fixed |
| S14 | Low | `docker/nginx.conf:6-12` | The nginx access log records `$request_uri`. That includes `/staff/orders?q=<customer phone or name>` searches and the `/orders/{uuid}` links that work like passwords. The README says logs never contain names or phones. | Log `$uri` without the query, or drop `q`. Treat `/orders/*` paths as sensitive. | Fixed |
| S15 | Low | `routes/api.go:14`, `routes/channels.go:8-10`, `listeners/example.go`, `events/example.go`, `commands/inspire.go` | Starter leftovers: `/api/version` reveals the framework version, an example broadcast channel authorises everyone at `/broadcasting/auth`, and there's an example event, listener and command. | Remove them, along with `TestTheAPIReportsLaravelsVersion`. | Fixed |
| S16 | Low | `docker/nginx.conf:63-81` | nginx passes the client's own `X-Forwarded-Host` / `Forwarded` headers through, and the app trusts them because nginx's address is private. `TrustHosts` limits the damage to the `APP_URL` host and its subdomains. | `proxy_set_header X-Forwarded-Host $host;` and `proxy_set_header Forwarded "";`. | Fixed |

### Correctness bugs

| ID | Severity | Location | Finding | Suggested fix | Status |
|---|---|---|---|---|---|
| B1 | Medium | `handlers/uploads/uploads.go:50-66`, `database/migrations/2026_12_11_000004_create_orders_tables.go:37` | A file name longer than 255 characters makes the upload fail with 500 (`varchar(255)`). The file has already been written to disk and no row points to it, so `uploads:prune` never deletes it. *Confirmed.* | Truncate the name to 255 characters (or validate it). Insert the row first, or delete the stored file when the insert fails. | Fixed |
| B2 | Medium | `handlers/shoporders/shoporders.go:44-54` | Status changes read the order, check `CanMoveTo` and then update without a condition. Two staff tapping at the same moment can both win, for example READY→COLLECTED and READY→CANCELLED, or fire the Ready event (and SMS) twice. Found by reading the code; a parallel curl test didn't reproduce it cleanly. | `UPDATE … WHERE id = ? AND status = ?` and check the number of rows changed, or `SELECT … FOR UPDATE` in a transaction. | Fixed |
| B3 | Low | `listeners/notify_customer.go:21` | An order moved READY→PRINTING→READY texts the customer a second time. The listener only skips READY→READY. | Store `ready_notified_at` and text only once. | Fixed |
| B4 | Medium | `actions/shops.go:31-56`, `actions/orders.go:45` | `SavePrices` deletes and then inserts. Two saves at once hit the unique index and one answers 500. *Confirmed:* 3 of 5 parallel pairs returned 500. Also, `PlaceOrder` reads the rules and bindings in two statements outside its transaction, so an order placed during a save can be priced from a mix of old and new lists (unconfirmed, narrow window). | Lock the shop row (`SELECT … FOR UPDATE`) at the start of `SavePrices`, or upsert. Load the rates inside the order transaction. | Fixed |
| B5 | Low | `handlers/settings/settings.go:82`, `support/pricing/pricing.go:97` | Binding prices have no upper limit (page prices are capped at 1,000,000 paisa), so `binding × copies` can overflow int64. *Confirmed:* an order total of −446,744,073,709,551,216 paisa. | Cap binding prices like page prices. Use checked multiplication. Add a `CHECK (total_paisa >= 0)`. | Fixed |
| B6 | Low | `actions/reports.go:125`, `handlers/shoporders/shoporders.go:49` | Revenue counts PAID orders that were later cancelled, while "unpaid" leaves cancelled orders out. Payment can also be changed on cancelled or collected orders. | Decide the rule: exclude cancelled orders from revenue or show them as refunds, and block payment changes on cancelled orders. | Fixed (revenue now leaves cancelled orders out) |
| B7 | Low | `resources/js/pages/Staff/Settings.tsx:45` | `toPaisa` quietly turns a negative or unreadable price (such as `1,50`) into Rs 0, so a typo makes that option free. | Validate and show an error instead of clamping to 0. | Fixed |
| B8 | Low | `database/seeders/seeders.go:40` | `SEED_OWNER_EMAIL` isn't lowercased, but login lowercases what's typed. An email with capitals in `.env` gives an account that can never log in. | Lowercase and trim it, as `admin.go` does. | Fixed |

### Tests

| ID | Severity | Location | Finding | Suggested fix | Status |
|---|---|---|---|---|---|
| T1 | Medium | `tests/feature/team_test.go`, `tests/feature/admin_test.go` | No test covers owners trying to manage a super-admin member who works at their shop (S4). Only shopless admins are covered. No test checks that seeding doesn't promote or recreate accounts (S3, S5). `TestTheSeederAddsThePlatformAdminFromTheEnvironment` asserts the promotion as intended behaviour. | Add negative tests for S3–S5. | Fixed |
| T2 | Medium | `support/pages` (no tests), `tests/feature/uploads_test.go` | Upload hardening is untested: name length, the 25 MB limit and 413, the upload rate limit, `MaxPages`, encrypted PDFs, `MaxImagePixels`, and PDF resource use (S1). | Unit tests for `pages.Count` with fixtures, and feature tests for each limit. | Fixed (no encrypted-PDF test file yet) |
| T3 | Medium | `tests/feature/security_test.go` | Nothing tests proxy handling: spoofed `X-Forwarded-For` (S2), and `Secure` cookies and redirects behind an HTTPS proxy (S9). | Feature tests that set `RemoteAddr` and forwarded headers. | Fixed |
| T4 | Medium | — | No concurrency tests: status race (B2), parallel price saves (B4). | Add tests that run two requests at once, or call the actions directly in goroutines. | Partly: tests run in one transaction, so true parallel requests can't be tested |
| T5 | Low | `resources/js/lib/pricing.ts` | The client pricing mirror has no tests and no shared fixtures with `support/pricing`. The frontend has no tests at all. | Shared JSON fixtures run by `go test` and a small Vitest suite. | Fixed (Playwright browser tests in CI) |
| T6 | Low | — | No tests for the binding price limit or overflow (B5), the download name (S7), the queue's 200-order limit (S10), or logout. | Add focused feature tests. | Fixed |

### Frontend

| ID | Severity | Location | Finding | Suggested fix | Status |
|---|---|---|---|---|---|
| F1 | Medium | `resources/js/pages/Orders/Create.tsx:311,417` | The order page shows only `items`, `collage_upload_ids`, `shop`, `customer_*` and `note` errors. The server also sends `items.0.copies`, `paper_size`, `mode` and so on. *Confirmed:* `copies: 2.5` returns `items.0.copies`, which the page never shows, so the customer is stuck with no message. | Show every error key the page doesn't handle in a summary Alert above the send bar. | Fixed |
| F2 | Low | `resources/js/pages/Orders/Create.tsx:683` | The Copies field accepts fractions (2.5 is sent and rejected, then hidden by F1). It can't be cleared: it jumps back to 1, so typing "5" gives "15". | `parseInt`, allow an empty value while typing, clamp on blur. | Fixed |
| F3 | Low | `resources/js/pages/Orders/Show.tsx:39` | `autoStart` is read only when the page first loads, so the status page keeps polling every 5 s after the order is collected or cancelled. | Call `stop()` when the status becomes final. | Fixed |
| F4 | Low | `resources/js/pages/Error.tsx:11-12` | The error page uses Tailwind classes, but the app has no Tailwind (`resources/css/app.css`), so 403/404/500 pages are unstyled and have no link home. | Rebuild it with MUI and `PublicLayout`, with a link home. | Fixed |
| F5 | Low | `resources/js/pages/Staff/Settings.tsx:98`, `resources/js/pages/Admin/Shops.tsx:61` | The QR code and shop links use `window.location.origin`, not `APP_URL`. A poster printed from `localhost` or another address points phones to the wrong place. The docs say the QR follows `APP_URL`. | Send the order URL from the server (`urls.Route`). | Fixed |
| F6 | Low | `resources/js/pages/Orders/Create.tsx:49-66,102` | No size or type check before upload. A large video uploads fully over mobile data before nginx answers 413, and then shows a generic "Upload failed". 429 isn't explained either. | Check `file.size` against 25 MB and the type first, and turn 413/429 into clear messages. | Fixed |
| F7 | Low | `resources/js/pages/Orders/Create.tsx:568` | The "Add photos" button text (`#b86f05` on white) has a contrast of about 3.9:1, below WCAG AA's 4.5:1. | Use a darker shade, such as `#8a5204`. | Fixed |
| F8 | Low | `resources/js/pages/Orders/Create.tsx:93,112` | Photo preview object URLs are never revoked, which leaks memory on low-end phones with many photos. | Call `URL.revokeObjectURL` on remove and on unmount. | Fixed |

### Docs vs code

| ID | Severity | Location | Finding | Suggested fix | Status |
|---|---|---|---|---|---|
| D1 | Medium | `README.md:119,164` | The public HTTPS guidance doesn't work as written (see S9). The README says the `Secure` cookie is automatic behind the proxy, and that `SESSION_SECURE_COOKIE=true` forces it. In Docker, neither is true. | Fix S9, then document the nginx change for TLS ending in front of it. | Fixed |
| D2 | Low | `docs/PLAN.md` | PLAN is out of date. It says orphan cleanup is "planned for v1.1" (shipped) and that staff are invited "in the database for now" (there's a team page). Its route table lists 11 of the 30 routes (no `/staff/orders`, team, account, admin, reports, `/ready`). Its data model leaves out `users.super_admin` and `uploads.purged_at`. Its security "To do" list and v1.1 list include shipped items. | Update it or point to FEATURES.md and `route:list`. | Fixed |
| D3 | Low | `README.md` ("Project layout") | Lists 8 handler packages and leaves out `team`, `account`, `passwords`, `memberpasswords`, `adminshops` and `home`. | Update the list. | Fixed |
| D4 | Low | `README.md` (Logs), `docs/FEATURES.md` (Security) | "Never the customer's name or phone" holds for app logs but not for nginx access logs (S14). | Fix S14 or say so. | Fixed |
| D5 | Low | `CLAUDE.md` (Architecture), `listeners/listeners.go:7` | CLAUDE.md says "a queued listener sends the SMS". `NotifyCustomerWhenReady` is a synchronous listener (`laravel.Listen`) that queues a notification. | Correct the sentence. | Fixed |
| D6 | Low | `CLAUDE.md`, `docs/PLAN.md` (QR code) | Both say the QR follows `APP_URL` / `DOCKER_APP_URL`. The code uses the browser's origin (F5). | Fix F5, or the docs. | Fixed |
| D7 | Low | `.env.example` | Ships unused starter variables (`REVERB_*`, `VITE_REVERB_*`, `AWS_*`, `SQS_*`, `REDIS_*`, `RESEND_API_KEY`, `SLACK_*`) and `SEED_OWNER_PASSWORD=password` with only a comment. | Trim the unused variables. Leave the seed password empty and require it (see S3). | Fixed |

The README's Docker quick start (`docker compose build`, `key:generate --show` without an `APP_KEY`, `up -d`), local development steps, and the env vars the app reads (`UPLOAD_*`, `SMS_*`, `TELNYX_*`, `SEED_*`) all match the code and `x-app-env`. The exception is `SESSION_SECURE_COOKIE` (S9). FEATURES' "112 tests" is accurate. Every other "Done" row was checked and works, with the caveats in S3–S5.

### Docker, CI and operations

| ID | Severity | Location | Finding | Suggested fix | Status |
|---|---|---|---|---|---|
| O1 | Low | `docker-compose.yml:119-121,142-143` | The `queue` and `scheduler` health checks are disabled, so a stuck worker or scheduler is never noticed and SMS or retention stops quietly. | A heartbeat-file health check, or alert on job age in `jobs`. | Fixed |
| O2 | Low | `Dockerfile:177-217`, `docker-compose.yml:65,150` | No container hardening (`read_only`, `cap_drop: [ALL]`, `no-new-privileges`), and base images aren't pinned by digest. | Add these to the app, queue, scheduler and web services, and pin digests. | Partly: hardened; images not pinned by digest |
| O3 | Low | `.github/workflows/ci.yml` | CI doesn't check `gofmt -l`, doesn't smoke-test the image it builds (start it and hit `/ready`), and uses actions by tag, not SHA. | Add a format check and an image smoke test, and pin actions. | Fixed |
| O4 | Low | `docker-compose.yml:37,68-69` | Postgres defaults to `chhapo`/`chhapo`. It isn't published to the host, but nothing warns when production runs with the default. | Require `POSTGRES_PASSWORD` (`${POSTGRES_PASSWORD:?}`). | Fixed |
| O5 | Low | `docker/nginx.conf:63-82` | nginx has no `limit_req` / `limit_conn` for `/api/shops/*/uploads` or `/login`, so all limiting happens in the app after the 25 MB body has been streamed. | Add nginx limits keyed on `$remote_addr`. | Fixed |
| O6 | Low | `resources/views/app.html:7-8`, `support/security/security.go:130` | Fonts come from `fonts.bunny.net`, which sends every visitor's IP to a third party and fails on a shop LAN without internet. | Self-host the font or use the system stack. | Fixed |

### Code structure

| ID | Severity | Location | Finding | Suggested fix | Status |
|---|---|---|---|---|---|
| C1 | Low | `handlers/settings/settings.go:111`, `handlers/team/team.go:141`, `handlers/reports/reports.go:99`, `handlers/shoporders/history.go:150` | Four near-copies of the "load my shop and authorise" helper. Authorization checks can drift apart. | One helper (for example `models.StaffShop(r, ability)`) used everywhere. | Fixed |

### Checked and fine

- Every staff query and download is scoped to the user's shop: order, item and upload IDs from another shop return 404. Uploads are claimed with `FOR UPDATE`, only within the same shop and only once.
- No raw SQL is built from strings. `reports.go` and the phone search use bound parameters, and LIKE patterns are escaped.
- CSRF covers every web route. The session cookie is `HttpOnly` and `SameSite=Lax`. Login regenerates the session ID. Changing a password (your own or a member's) signs out other sessions and remember cookies through the password fingerprint.
- Stored file names are random. `Content-Disposition` is sanitised by the framework. The framework's private disk route needs signed URLs. Downloads send `nosniff` and a sandbox CSP.
- CSP with a nonce, HSTS only on https, and production errors show "Server Error" with no details. Logged SQL errors don't include bound values. Queued SMS payloads are encrypted.
- No secrets in the repo or image (`.env` is git- and docker-ignored). The image runs as a non-root user.
- Reports use the right time-zone conversion for `timestamp without time zone` columns that hold UTC.
- Server and client pricing agree, apart from options the shop doesn't price (the client shows Rs 0, and the server refuses with a clear message; already planned in FEATURES).
