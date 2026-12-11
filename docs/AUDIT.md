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

| # | Finding | Suggestion | Priority |
|---|---|---|---|
| U1 | The page asks for paper size and print settings (steps 1–2) before the files (step 3). Customers arrive wanting to send a file first, and the settings mean little before they see their file list. | Make "Add files" step 1, then the settings, then the photo sheet and the customer's details. | P1 |
| U2 | The bottom bar shows "Rs 0" and a greyed "Send to shop" without saying why it's disabled. | Show the reason in the bar: "Add a file to continue", then "Enter your name". | P1 |
| U3 | Everything is in English (`<html lang="en">`). Many customers, and most shop staff, are more at ease in Nepali. | Nepali/English switch, Nepali by default for customers (see N1). | P1 |
| U4 | The phone field accepts any digits, but SMS is only sent to 10-digit Nepali mobiles (98/97…). A customer who types a landline or a typo gets no text and isn't told. | Check the number on the form ("98XXXXXXXX"), and say "We'll text you when it's ready" beside the field. | P2 |
| U5 | "Copies" is a plain number field. On phones, +/− steppers are easier. | Stepper buttons, and the per-file price shown next to each file. | P2 |
| U6 | Upload progress, retry after a failed upload on a weak mobile connection, and large photos *not checked*. | Show progress for each file, a retry button, and shrink photos in the browser before upload (most phone photos are 3–8 MB). | P2 |
| U7 | No preview. Customers can't check they picked the right file or see how many pages it has before sending. | Thumbnail of the first page for each file, with its page count. | P3 |

### Order status page (`/orders/{id}`)

| # | Finding | Suggestion | Priority |
|---|---|---|---|
| U8 | Shows the status, but not how long the wait is. | Show the place in the queue ("3 orders before yours"), and an estimated ready time once the shop sets an average time per order. | P2 |
| U9 | No way to contact the shop or find it. | Shop phone (tap to call), opening hours and a map link. | P2 |
| U10 | Customers lose the link after closing the tab. | Tell them to save it or keep the SMS. Later, show order history by phone number (already planned). | P3 |

### Staff screens

| # | Finding | Suggestion | Priority |
|---|---|---|---|
| U11 | The demo queue is empty ("Nothing here" in all columns), so the demo shows nothing of the product's value. | Demo data: seed about 10 orders across New, Printing and Ready, plus a few weeks of history so Reports has charts. Reset it nightly (see O2). | P1 |
| U12 | No sound or alert for a new order (already "Next" in FEATURES.md). At a busy counter, staff won't watch the screen. | A sound plus a browser notification, and the new order's count in the tab title: "(2) Print queue". | P1 |
| U13 | Staff usually work from a phone or a cheap tablet at the counter. The staff screens at phone size, and the 7-item top menu on small screens, are *not checked*. | Check them at 390 px. Use a bottom navigation bar on phones and big buttons for "Start printing" and "Ready". | P1 |
| U14 | Desktop staff can't drive the queue from the keyboard. | Keyboard shortcuts: open the next order, download all files as a ZIP, mark it ready. | P3 |
| U15 | Each file is downloaded one at a time. | "Download all" as a ZIP for each order. | P2 |

## 3. What Nepali photocopy shops need (missing features)

These come from how a typical Nepali photocopy/xerox shop near a campus, government office or bazaar works. Most of its income is **walk-in work**, not online orders.

| # | Feature | Why it matters in Nepal | How to build it | Priority |
|---|---|---|---|---|
| N1 | **Nepali language** (नेपाली), रु. amounts, optional Nepali numerals | Customers and staff read Nepali first. Most competing tools are English-only. | Translation files for the React pages and a language switch. The server only sends codes, so most strings are in the frontend. | P1 |
| N2 | **Walk-in / counter orders** | Most jobs arrive by pen drive, Viber/WhatsApp, or a paper to xerox. If only QR orders go into Chhapo, reports and income are wrong. | "New order" button on the queue: staff pick a service, enter pages and copies, optionally attach files, and take cash. The same order model with `source = counter`. | P1 |
| N3 | **Fonepay / NepalQR payment** | Almost every shop already has a Fonepay QR sticker. It costs nothing to integrate and customers already use it. | First step: the owner uploads the shop's Fonepay QR image. The order and status pages show it with the amount, the customer taps "I've paid", and staff check their phone and mark it paid. eSewa/Khalti API checks come later. | P1 |
| N4 | **Services beyond printing** | Photocopy of a paper (no file), scanning to PDF or email, lamination, spiral binding of loose pages, PP-size photos, citizenship (नागरिकता) front and back copied onto one A4, and online form filling (Lok Sewa, passport, DV) are daily jobs. | A **service catalogue** in Settings: name, unit (page, piece, set) and price. Orders can hold service lines as well as file lines. | P1 |
| N5 | **PP-size / passport photo sheet** | The most common photo job: 35×45 mm photos, 8–16 on one sheet, for forms. | Add a "PP size" layout to the photo sheet (fixed size, number of copies) beside the free 12-photo layout. | P2 |
| N6 | **Word and PowerPoint files** | Students mostly send `.docx` and `.pptx`, not PDF. Today they must be converted somewhere else first. | Convert to PDF on the server with LibreOffice headless in the queue worker, then count pages as usual. Already "Planned", but in Nepal it should be P1. | P1 |
| N7 | **Page ranges** ("1-5, 8") | Students print one chapter of a long PDF. | Already "Next". | P1 |
| N8 | **Udharo / credit accounts (खाता)** | Offices, schools and regular customers pay monthly. Shops keep this in a notebook today. | Customer accounts with a balance: orders can go "on account", payments reduce the balance, and there's a monthly statement. | P2 |
| N9 | **Bikram Sambat (BS) dates** | Bills, reports and staff all think in BS (२०८३ मंसिर). | Show the BS date beside the AD date on receipts and reports, and offer BS date ranges in reports. | P2 |
| N10 | **Bill / receipt with PAN or VAT** | Offices and institutions ask for a bill showing the shop's PAN/VAT number. | Printable receipt (thermal 58/80 mm and A4) with shop name, PAN/VAT, a running bill number and BS date. VAT line optional (already "Planned"). Check the IRD rules before calling it a tax invoice. | P2 |
| N11 | **Local SMS gateway** (Sparrow SMS, Aakash SMS) | Telnyx to NTC/Ncell is expensive and unreliable. Local gateways are cheap and deliver well. | Add a `sparrow` sender beside `telnyx` in `notifications/`, chosen by `SMS_SENDER`. | P2 |
| N12 | **Viber / WhatsApp link instead of SMS** | Free for the shop, and customers already use them. | A "Send on Viber/WhatsApp" button on the order page that opens a prefilled message to the customer's number (no API cost). | P2 |
| N13 | **Student and bulk discounts** | Campus shops give students lower rates and give discounts on bulk jobs. | Tiered price per page (for example over 100 pages) and a "student" checkbox, applied on the server. Already "Planned". | P3 |
| N14 | **Shop hours and holidays** | Customers order at night or on Saturday and expect it ready. Shops close for Dashain and Tihar. | Opening hours in Settings. Outside them, the order page says when the order will be printed. | P2 |
| N15 | **Expenses and simple profit** | Owners want to know whether paper, toner and rent are covered. | Record expenses (paper reams, toner, electricity). Reports show income minus expenses. | P3 |
| N16 | **Works on bad internet** | Load-shedding is rare now, but shop internet still drops. Staff must keep working. | An installable app (PWA) for staff. Counter orders saved offline and sent when the connection is back. | P3 |
| N17 | **Shop self sign-up and subscription** | Needed to sell Chhapo to many shops, not one by one. | Already "Planned". Add a free trial and a monthly fee paid by Fonepay or eSewa. | P3 |

## 4. Demo server and operations

| # | Finding | Suggestion | Priority |
|---|---|---|---|
| O1 | photocopy.mishra.eu.org has **no database backup** yet. | A cron job with `pg_dump` into `/srv/chhapo/backups`, kept 14 days, like hajiri. | P1 |
| O2 | No **nightly demo reset**. Visitors' test orders and uploads pile up, and anyone can change the demo owner's password. | A `demo:reset` command (like pharmacy's) that reseeds the demo shop, demo orders and logins, run by cron at 02:00 Nepal time. Block password and email changes for demo logins when `DEMO_MODE=true`. | P1 |
| O3 | Demo logins aren't shown on the login page. | When `DEMO_MODE=true`, show "Demo: owner@chhapo.test / password" and a one-tap sign-in for the owner and staff demo accounts. | P2 |
| O4 | No **browser end-to-end tests** (already "Next"). The order page is the riskiest part (uploads, per-file options, price). | Playwright tests for placing an order from a phone and for staff moving it through the queue. | P2 |
| O5 | Deploying needs manual steps (build on the Mac, copy over, restart). | A `deploy/mumbai/deploy.sh` like hajiri's: build the frontend and arm64 binary, copy them, migrate, restart, check `/ready`. | P2 |
| O6 | The Mac has Node 20, but `package.json` needs 22.18+ or 24.11+. The build worked anyway. | Install Node 22 or 24 on the Mac, or build the frontend on a server. | P3 |
| O7 | No error tracking (already "Planned"). | Turn on the OpenTelemetry exporter to a free Sentry project. | P3 |

## 5. Suggested order of work

1. **Make the demo convincing:** O1, O2, U11, O3. It's mostly seeding and cron, and every later demo benefits.
2. **Make it usable at a real counter:** N2 (walk-in orders), N4 (services), N3 (Fonepay QR), U12 (new-order sound), U13 (staff screens on phones).
3. **Customer flow:** U1 and U2 (upload first, clear "why can't I send"), N6 (Word/PPT), N7 (page ranges), N1 (Nepali).
4. **Running the business:** N10 (receipts with PAN), N9 (BS dates), N8 (udharo), N11 or N12 (cheaper notifications), U8 and U9 (status page).
5. **Selling to many shops:** N17, N13, N15, N16.
