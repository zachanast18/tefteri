# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Household members sharing a self-hosted Teftéri instance. Primary usage has two distinct moments: phone-first receipt capture immediately after a purchase (checking the total against the photo, choosing who paid, and putting the phone away) and desktop review at the end of the month (ledger filtering, budgets, subscriptions, and CSV export).

## Product Purpose

Track household spending in one place without cloud lock-in or accounting bloat. Teftéri turns receipt photos, manual entries, and recurring subscriptions into a shared, per-household ledger that stays fast for everyday spending while supporting optional attribution and splitting when households want it.

## Positioning

A self-hosted Go and SQLite household account book built specifically around real-world Greek and English thermal receipts (local Tesseract `ell+eng` OCR and AADE `q1.php` QR lookup), per-household AES-GCM encryption, and optional paid-by/split tracking that never slows down simple expense logging.

## Operating Context

- Self-hosted via Docker Compose (e.g., home Proxmox or Debian Docker host) behind HTTPS, using a single SQLite database with per-household data encryption keys wrapped by a server `MASTER_KEY`.
- Invite-only user enrollment, passkey-first (WebAuthn) and password + TOTP MFA authentication, and multi-household switching with strict server-enforced household isolation.
- Mobile capture at 390px (receipt photo, OCR/QR review, Needs review inbox) and desktop management at 1440px (Overview, paginated Ledger, Subscriptions, Household/Security settings).

## Capabilities and Constraints

- Existing stack: Go (`html/template` server-rendered pages), lightweight vanilla CSS/JS, SQLite, local Tesseract (`ell+eng`), `gozxing` QR decoding.
- Preserve existing routes, user accounts, households, receipts, Compose project/volume identifiers, and database compatibility.
- Core workflows: Scan receipt -> OCR/QR -> Review or save to Needs review inbox -> Ledger (paginated, Paid-by filter, CSV export), Category budgets (single full calendar month), Subscriptions & renewal reminders, Paid-by & optional equal/custom splits.
- External network calls are restricted to user-initiated AADE QR lookups (`www1.aade.gr/tameiakes/myweb/q1.php`); no external cloud analytics or third-party trackers.

## Brand Commitments

- Brand name: **Teftéri** in visible text (`Τεφτέρι` for Greek wordmark); ASCII `tefteri` for technical identifiers.
- Tagline for newcomers (sign-in / README): "Household spending, in one place."
- App icon: ledger-page motif.
- Bilingual merchant and receipt support (Greek and English).

## Evidence on Hand

- Live Go application, templates, and test suite in `internal/web`, `internal/ocr`, `internal/imageproc`, `internal/db`, `internal/money`, `internal/recurrence`.
- Verified README screenshots in `docs/screenshots/` (`overview-desktop.png`, `overview-mobile.png`, `review-desktop.png`, `ledger-desktop.png`).
- Deployment and recovery documentation in `README.md` and `RUNBOOK.md`.

## Product Principles

1. **Keep spending tracking simple; splits stay optional** — Never force split workflows or accounting complexity onto households that only want to log what they spent.
2. **Greek and English thermal receipt & AADE QR accuracy** — Prioritize reliable capture, readable photo verification alongside the form, and safe recovery when OCR or QR lookup is uncertain.
3. **Self-hosted privacy and zero cloud dependencies** — Per-household encryption, strict server-side household isolation, and no third-party tracking or external SaaS dependencies.
4. **Capture fast on a phone, review comfortably on desktop** — Optimize receipt review for one-handed mobile use while keeping monthly ledger tables, budgets, and exports clear at desktop widths.

## Accessibility & Inclusion

- Keyboard-accessible controls, visible focus states, sufficient text contrast, and accessible names on icon-only links across mobile (390px) and desktop (1440px).
- Full Greek (UTF-8, accented characters, long merchant names) and English UI/data support, including UTF-8 BOM CSV exports.
