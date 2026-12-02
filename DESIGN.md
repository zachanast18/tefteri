---
name: Teftéri
description: Household spending, in one place.
colors:
  evergreen: "#215440"
  evergreen-hover: "#183E2F"
  evergreen-soft: "#E5EFEA"
  evergreen-border: "#C6D9CF"
  evergreen-info-border: "#B9D1C4"
  paper: "#F7F4ED"
  surface: "#FFFDFA"
  surface-recessed: "#EFECE3"
  ink: "#202820"
  ink-muted: "#5C655C"
  rule: "#D8D5CB"
  control-edge: "#748074"
  brick: "#9E382F"
  brick-soft: "#F9EAE8"
  brick-border: "#D7ACA7"
  warn: "#7D5112"
  warn-soft: "#FAF1DF"
  warn-border: "#D6B77B"
typography:
  display:
    fontFamily: "Georgia, Cambria, \"Times New Roman\", Times, serif"
    fontSize: "2.25rem"
    fontWeight: 600
    lineHeight: 1.15
    letterSpacing: "-0.02em"
    fontFeature: "\"tnum\" 1"
  headline:
    fontFamily: "Georgia, Cambria, \"Times New Roman\", Times, serif"
    fontSize: "1.25rem"
    fontWeight: 600
    lineHeight: 1.35
    letterSpacing: "-0.01em"
  body:
    fontFamily: "system-ui, -apple-system, \"Segoe UI\", Roboto, \"Noto Sans\", \"Liberation Sans\", sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: 1.45
  label:
    fontFamily: "system-ui, -apple-system, \"Segoe UI\", Roboto, \"Noto Sans\", \"Liberation Sans\", sans-serif"
    fontSize: "0.875rem"
    fontWeight: 600
    lineHeight: 1.3
rounded:
  sm: "4px"
  md: "6px"
  pill: "999px"
spacing:
  xs: "0.25rem"
  sm: "0.5rem"
  md: "1rem"
  lg: "1.5rem"
  xl: "3rem"
components:
  button-primary:
    backgroundColor: "{colors.evergreen}"
    textColor: "#ffffff"
    rounded: "{rounded.md}"
    padding: "0.625rem 1.125rem"
  button-primary-hover:
    backgroundColor: "{colors.evergreen-hover}"
    textColor: "#ffffff"
  button-secondary:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.ink}"
    rounded: "{rounded.md}"
    padding: "0.625rem 1.125rem"
  household-pill:
    backgroundColor: "{colors.evergreen-soft}"
    textColor: "{colors.evergreen}"
    rounded: "{rounded.pill}"
    padding: "0.15rem 0.625rem"
---

# Design System: Teftéri

## Overview

**Creative North Star: "The Household Account Book"**

Teftéri looks and behaves like a quiet, well-kept household account book: generous whitespace around totals, merchant names anchored on the left, tabular numerals aligned on the right, and fine `1px` rules separating entries. It is built for two moments—one-handed phone capture right after a purchase and calm desktop review at the end of the month—without SaaS clutter, gradients, or decorative paper textures.

**Key Characteristics:**
- Warm paper-and-ink palette (`#F7F4ED` paper, `#FFFDFA` surface, `#202820` ink) with restrained evergreen (`#215440`) reserved for primary actions and active state.
- Bilingual Greek and English typography with right-aligned `tabular-nums` on every monetary figure.
- Flat, rule-driven hierarchy: `1px solid` dividers organize content instead of nested cards or drop shadows.

## Colors

A warm archival paper-and-ink palette with one restrained evergreen accent and semantic brick/amber status pairs.

### Primary
- **Deep Ledger Evergreen** (`#215440`): Primary CTA (`Scan receipt`, `Save expense`), active navigation highlight, links, focus ring, and spending bars.
- **Evergreen Hover** (`#183E2F`): Hover background for primary buttons and `.skip-link:hover`, and link hover state.
- **Evergreen Wash** (`#E5EFEA`): Active nav background, active household pill/select fill, info panel fill, and highlighted merchant-rule row.
- **Evergreen Border** (`#C6D9CF`) & **Evergreen Info Border** (`#B9D1C4`): Hairline borders for household pills, selects, and info banners.

### Neutral
- **Warm Ledger Paper** (`#F7F4ED`): Page background (`--paper` / `--bg`).
- **Crisp Sheet Surface** (`#FFFDFA`): Form inputs, cards/panels, and secondary button surface (`--surface`).
- **Recessed Paper** (`#EFECE3`): Subtle recessed surface token (`--surface-recessed`).
- **Ledger Ink** (`#202820`): Primary headings, body text, and amounts (`--ink`).
- **Muted Ink** (`#5C655C`): Secondary metadata, table headers, timestamps, and field hints (`--ink-muted`).
- **Hairline Rule** (`#D8D5CB`): Table row dividers, section borders, and panel outlines (`--rule`).
- **Control Edge** (`#748074`): Input and control border contrast edge (`--control-edge`).

### Semantic
- **Brick Red** (`#9E382F`), **Brick Soft** (`#F9EAE8`), **Brick Border** (`#D7ACA7`): Refunds, danger buttons, error panels, and budget overages.
- **Warm Amber** (`#7D5112`), **Amber Soft** (`#FAF1DF`), **Amber Border** (`#D6B77B`): Warning/check prompts, OCR review notices, and upcoming renewal banners.

### Named Rules
**The Restrained Ink Rule.** Evergreen (`#215440`) is reserved for primary CTAs, active navigation, links, and focus indicators; never flood surfaces or decorative chrome with accent fills.

## Typography

**Display Font:** `Georgia, Cambria, "Times New Roman", Times, serif` (used for the `Teftéri` wordmark and Overview month heading).
**Body Font:** `system-ui, -apple-system, "Segoe UI", Roboto, "Noto Sans", "Liberation Sans", sans-serif` (Greek-capable UI stack).
**Numerals:** `font-variant-numeric: tabular-nums` (`.num`, `.amount-cell`, `.total-figure`).

**Character:** Medium-weight editorial serif anchors the wordmark (with acute accent headroom) and monthly hero total, paired with a neutral Greek-capable sans-serif for dense ledger tables and mobile forms.

### Hierarchy
- **Display / Hero Total** (`600`, `2.25rem`, `1.15`, `-0.02em`, `tabular-nums`): Monthly confirmed spending figure on Overview.
- **Wordmark / Brand** (`600`, `1.25rem`, `1.35`, `-0.01em`, serif): Header `Teftéri` brand mark with `padding-top: 2px` for accent headroom.
- **Body** (`400`, `1rem` / `16px`, `1.45`): Base copy, ledger rows, and form inputs (16px minimum prevents iOS zoom).
- **Label / Secondary** (`600`, `0.875rem`, `1.3`): Form labels, compact controls (`.btn-sm`), table headers, and metadata.

### Named Rules
**The Aligned Figure Rule.** All monetary amounts use `.num` (`tabular-nums`) and right-alignment in tables and mobile transaction lists so decimals align vertically down the page.

## Layout

- **Container:** `.header-inner` and `.main-wrap` are centered with `max-width: 1120px`, `1rem` horizontal padding on mobile (`1.75rem` at `>= 720px`).
- **Breakpoints:**
  - `520px` (max-width): Tightens `.nav-link` horizontal padding (`0.375rem 0.5rem`, `0.875rem`) so `Overview`, `Ledger`, `Subscriptions`, and `Account` sit on a single row at 390px.
  - `720px` (min-width): Switches Overview to two-column `.overview-grid`, expands `.ledger-filters-disclosure`, and allows `.btn-sm` compact `38px` height.
  - `820px` (min-width): Switches Receipt Review (`.review-layout`) to side-by-side form (order 1) + constrained `.receipt-full-desktop` viewer (order 2).

## Elevation & Depth

Teftéri is **flat-by-default**. Surfaces sit on `--paper` (`#F7F4ED`) and `--surface` (`#FFFDFA`) separated by `1px solid var(--rule)` hairline dividers rather than shadows. Shadows are used only on floating overlays: `.nav-account-dropdown` (`0 6px 18px rgba(32, 40, 32, 0.12)`) and `dialog.receipt-dialog::backdrop` (`rgba(27, 26, 23, 0.65)`).

### Named Rules
**The Flat-By-Default Rule.** Never add drop shadows or gradients to static panels, transaction rows, or summary bands.

## Shapes

- **Standard radius:** `6px` (`--radius`) for buttons, inputs, panels, and nav links.
- **Inner media radius:** `4px` for receipt thumbnails, previews, and dialog images.
- **Pills:** `999px` for `.household-pill` and `.household-select`.

## Components

Tactile, restrained controls with clear focus states and generous touch targets.

### Buttons
- **Shape:** `6px` (`--radius`), `min-height: 44px` on mobile (`.btn-sm` uses `44px` on mobile, `38px` at `>= 720px`).
- **Primary:** `--evergreen` fill, `#ffffff` text, `0.625rem 1.125rem` padding; hover shifts to `--evergreen-hover`.
- **Secondary:** `--surface` fill, `--ink` text, `1px solid var(--rule)` border; hover shifts to `--surface` (`#FFFDFA`).
- **Danger:** `--surface` fill, `--brick` text, `1px solid var(--brick-border)`; hover shifts to `--brick-soft`.

### Chips / Household Pill
- **Style:** `--evergreen-soft` fill, `--evergreen` text, `1px solid var(--evergreen-border)`, `999px` radius.
- **Switcher:** `.household-select` keeps `min-height: 44px` for reliable touch switching.

### Panels / Containers
- **Corner Style:** `6px` (`--radius`) with `1rem` padding and `1px solid` borders (`var(--rule)`, `var(--warn-border)`, `var(--brick-border)`, `var(--evergreen-info-border)`).
- **Shadow Strategy:** None at rest.

### Inputs / Fields
- **Style:** `1px solid` border (`--rule` / `--control-edge`), `--surface` background, `6px` radius, `16px` font size.
- **Focus:** `2px solid var(--evergreen)` outline with `2px` offset via `:focus-visible`.

### Navigation
- **Desktop & Mobile:** Primary links (`Overview`, `Ledger`, `Subscriptions`) plus `Needs review` badge when drafts > 0, and `Account` `<details>` dropdown (`Household`, `Security`, `Sign out`) keeping mobile header single-row at 390px.

### Ledger & Receipt Review
- **Ledger:** Desktop table + mobile grouped `.mobile-tx-list` separated by hairline rules; search-first bar with collapsible `Filters` disclosure on mobile; 50-row pagination.
- **Receipt Review:** Mobile-first thumbnail + `View full receipt` modal trigger (`<dialog>` with focus restoration); side-by-side `70vh`-capped receipt preview on desktop (`>= 820px`).

## Do's and Don'ts

### Do:
- **Do** keep tabular numerals (`.num`) right-aligned in every ledger table, mobile list, and summary.
- **Do** reserve evergreen (`#215440`) for primary CTAs, active nav state, links, and focus rings.
- **Do** maintain `44px` minimum touch targets on mobile controls and visible `:focus-visible` outlines.
- **Do** use `1px solid` hairline rules and whitespace to structure ledger entries.

### Don't:
- **Don't** add decorative paper textures, torn edges, gradients, or drop shadows on resting surfaces.
- **Don't** wrap individual transactions in repeated cards; keep the ledger as aligned rows with quiet dividers.
- **Don't** hard-code hex colors outside `:root` tokens or use a blanket `0.01ms` `prefers-reduced-motion` override.
