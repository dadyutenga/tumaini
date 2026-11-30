# Requirements audit

30 November 2026. The requirements are those in `BMS_REQUIREMENTS_CHECKLIST.md` (from the Website Design and Screen Specification); the code checked is `dev` plus the offline POS branch.

**How it was checked.** Each requirement was looked up in the code (pages, API routes, database rules) and in the automated tests CI runs. Nothing was clicked through in a browser, and the live server was not checked. So ✅ means "built, and backed by the code or a test", not "accepted by the owner".

Legend: ✅ done · 🟡 partial · ❌ missing · ➖ not applicable · ? not checked

## Summary

- **Almost every P0 requirement is built.**
- **Offline POS (C-13, P-14) was the one unfinished P0 item.** It is completed on this branch:
  - The server side was written by a Cursor agent.
  - This branch fixes three bugs in it and connects the POS screen to it.
- **Partial P0 items to follow up:**
  - phone layout of tables (L-11);
  - export and totals on every table (C-01);
  - Retry buttons (C-12);
  - required-field stars (G-06);
  - sending payslips by WhatsApp (H-08).
- **Decisions for the owner:**
  - The Admin no longer has Point of sale (owner decision, 30 November), while V-02 lists POS for the Admin.
  - Four compliance tables from the old design are still in the database (X-05).
  - An optional email (SMTP) setting exists, which section 5.3 lists as extra.

## Offline POS review (C-13, P-14)

**What was built (server, Cursor agent, `1440cc7`):**
- An offline sale is sent with an id the device chose, `origin: "offline"`, the time it was made and the prices shown.
- Sending it twice is harmless.
- Stock may go negative, and the Manager is notified.
- Receipt-number blocks per device.
- Device registration and heartbeats.
- A change feed filtered by permissions, and a first full download (`/sync/bootstrap`).

It is well structured, with tests for each rule.

**Problems found and fixed on this branch (`b35aed7`):**

1. **A till could set its own prices.**
   - *Problem:* any sale marked "offline" kept the price the device sent, so any user who can sell could post a sale at a price of their choosing. P-08 says prices are fixed for staff.
   - *Fix:* a device price is now accepted only if the product had it within the last 30 days (a device catalogue may be older than a price change). Any other price is refused (`price_not_allowed`).
2. **Sales could be dated in the future.**
   - *Problem:* the sale date came from the device clock.
   - *Fix:* a device time more than five minutes ahead of the server is replaced by server time.
3. **A sale made on a day that was then closed could never be posted.**
   - *Problem:* the server parked it and filed a reopen request, but it stored its refusal under the request's idempotency key, so every retry got the same refusal back after the day was reopened, and nothing else posted the parked sale.
   - *Fix:* the refusal is no longer stored. After the day is reopened, the device's next retry posts the sale on its own day, and the parked copy is cleared.

Each fix has an API test (`offline_pos_test.go`).

**The POS screen, before this branch:** it kept offline sales, but sent them later as ordinary sales:
- dated the day they were sent, at that day's price;
- refused if stock had run out meanwhile;
- stuck in the queue forever, without a reason, when anything failed.

It also had these gaps:
- **Products:** offline it could find only the 24 products on the first page.
- **Cash account:** a page opened offline had no cash account to pay into.

**After (`e89ff35`):**
- **What is sent:** offline sales use the server's offline contract.
- **Retries:** sending is retried after a lost connection or a server failure, and every minute. A sale for a closed day waits for the day to be reopened. A refused sale stops with the reason.
- **Queue list:** "Sync offline" lists the waiting sales, with Send now and Remove.
- **Kept on the device:** the whole catalogue the person may sell, the money accounts and the customers.

**Still not used by the POS (P1):**
- *Receipt numbers offline:* device registration, receipt-number blocks and heartbeats. An offline sale gets its receipt number when it is sent, so it cannot be printed with a number while offline.
- *Customers made offline:* the server accepts them, but the POS quick-add still needs a connection.

## Part 1: global requirements

| ID | Status | Notes |
|---|---|---|
| G-01 | ✅ | Layout responds at phone, tablet and desktop widths |
| G-02 | ? | Not checked on a tablet |
| G-03 | ✅ | Design system tokens; logo top-left |
| G-04 | ✅ | `npm run i18n:check` in CI; a test opens every screen in Swahili |
| G-05 | ✅ | "+ New" menu (`QuickNewMenu`), floating on phones |
| G-06 | 🟡 | Approvals are in place; the required-field star is used only on some forms |
| G-07 | ✅ | History tab on records; audit log |
| G-08 | ? | Not measured |
| G-09 | ✅ | `formatMoney`, TZS |
| G-10 | ? | Not checked |
| L-01 to L-08, L-10 | ✅ | `DashboardLayout`, `Toolbar`, `SearchPalette`; menus follow permissions (`useVisibleRoutes`) |
| L-09 | ✅ | Breadcrumbs in the layout |
| L-11 | 🟡 | Phone menu and floating "+ New" are in place. Tables scroll sideways instead of becoming cards |
| C-01 | 🟡 | 25 per page; sorting only on columns that enable it. Excel/PDF export is on Reports and some lists, not every table, and totals rows only on some |
| C-02 | ✅ | Unsaved-changes warning in the shared form dialog |
| C-03, C-04 | ✅ | Refused by the server and the database (tests) |
| C-05 to C-10 | ✅ | `StatusBadge`, `ConfirmDialog`, approvals, `RecordHistoryTab`, `AttachmentsSection` |
| C-11 | ? | Not checked |
| C-12 | 🟡 | Loading states are in place; a Retry button exists only on some pages (Dashboard, Products, Backups) |
| C-13 | ✅ | Completed on this branch (see above) |

## Part 2: roles and permissions

| ID | Status | Notes |
|---|---|---|
| R-01 to R-06 | ✅ | Role grants (migrations 360 to 371), per-user overrides, roles grid; `role_access_test`, `rbac_authorization_test` |
| V-01 to V-21 | ✅ | With one change: **V-02** lists POS for the Admin, but the owner took POS off the Admin on 30 November (`371_admin_no_pos`) |
| A-01 to A-08 | ✅ | Approval kinds for discount, refund, price change, expense, void and day reopen; limits in Settings; audit entries |
| B-01 to B-06 | ✅ | Business A/B on records and reports, enforced by the server (`business_division_test`) |
| (owner request) | ✅ | The Admin role cannot be given to another account (30 November) |

## Part 3: screens and features

| Area | Status | Notes |
|---|---|---|
| AU-01 to AU-08 | ✅ | 15-minute lockout with the owner notified; reset code by SMS; first-login password change; 30-minute idle sign-out with a warning a minute before; POS cart kept as a draft on the device; one-time setup, no public sign-up |
| D-01 to D-12 | ✅ | `Dashboard.tsx` (business view, inline approvals, Staff Home) |
| P-01 to P-15 | ✅ | `Pos.tsx`: barcode, serials, hold, split payment, credit sale, discount approval, send receipt. P-14 completed on this branch |
| S-01 to S-12 | ✅ | Sales, returns, Excel import, barcode label, stock count sheet, transfers, customers and suppliers with statements, purchases |
| SV-01 to SV-10 | ✅ | Clients, projects (table and board), catalogue, quotations, invoices with deposits, documents, tasks, renewals (reminders at 30 and 7 days), contractors |
| PJ-01 to PJ-12 | ✅ | `ProjectDetail.tsx`; renewal created when a project closes (`services/misc.go`) |
| NJ-01 to NJ-08 | ✅ | New Job from Staff Home |
| DJ-01 to DJ-21 | ✅ | Board with drag and drop, versions, client approval link (no login, 14 days), revision counter, timer, print orders |
| F-01 to F-08 | ✅ | Accounts and transfers, transactions with corrections, payments, aged debts with reminders, recurring expenses, petty cash, end-of-day closing |
| H-01 to H-07, H-09 | ✅ | Employees, attendance, leave, advances (repaid from salary), commissions, payroll (generate, approve, pay) |
| H-08 | 🟡 | Payslips print and download; **sending one by WhatsApp was not found** |
| RP-01 to RP-06 | ✅ | `Reports.tsx` with CSV/Excel/PDF; profit and loss for A, B and the total |
| N-01 to N-04 | ✅ | Notifications by role; the owner is told of locked accounts |
| U-01 to U-05 | ✅ | Force sign-out, roles grid, audit log, login history, backups with a password-confirmed restore. The daily backup on the server was not checked |
| ST-01 to ST-05 | ✅ | Settings sections (redesigned 30 November) |
| DOC-01 to DOC-07 | ✅ | Narrow receipt with warranty lines; reprints marked COPY; numbering never repeats |
| I-01 to I-07 | ✅ | SMS by webhook (provider set on the server), WhatsApp share links, 58/80 mm receipt, keyboard barcode scanner, barcode labels, product import. I-06 export is partial, see C-01 |

## Part 4: acceptance workflows

| ID | Status | Notes |
|---|---|---|
| W-A to W-G | ✅ in API tests | Each workflow is covered by the backend integration tests (`acceptance_test`, `services_flow_test`, `sales_flow_test`, `purchasing_flow_test`, `finance_flow_test`, payroll, design and role tests). None was run end to end in a browser |

## Part 5: extra scope

| ID | Decision | Status |
|---|---|---|
| X-01 multi-tenant | Remove | ✅ removed (`340_remove_multitenancy`) |
| X-02 public sign-up | Replace | ✅ one-time setup |
| X-03, X-04 MFA, API keys | Remove | ✅ removed (`341_remove_mfa_api_keys`) |
| X-05 access reviews, privacy requests, legal holds, retention | Remove | 🟡 Still in the database, unused by any code. The retention periods were recorded (`320_retention_decisions`). **Removing them needs a migration that deletes tables: owner to decide** |
| X-06 audit seals | Keep | ✅ |
| X-07 statutory payroll | Keep, optional | ? whether it is off by default was not checked |
| X-08 branches | Keep | ✅ |
| 5.3 email (SMTP) | Remove or keep off | 🟡 An optional SMTP setting exists; messages otherwise go by SMS and WhatsApp |

## Gaps to follow up

| # | ID | Gap | Priority |
|---|---|---|---|
| 1 | L-11 | Tables do not become cards on a phone | P0 |
| 2 | C-01, I-06 | Excel/PDF export and totals rows are not on every list | P0 |
| 3 | C-12 | Retry button on every error, not only on some pages | P0 |
| 4 | G-06 | Mark every required field with a star | P0 |
| 5 | H-08 | Send a payslip by WhatsApp | P0 |
| 6 | C-13 | Numbered receipts while offline: register devices and use receipt-number blocks | P1 |
| 7 | X-05 | Decide whether to drop the unused compliance tables | P1 |
| 8 | V-02 | Confirm the Admin should not have Point of sale | P1 |
