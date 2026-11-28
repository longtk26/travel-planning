---
name: Đi Đâu
description: Modern Vietnamese field guide & transit-ticket design system for destination discovery, time-blocked itineraries, and SePay group funds.
colors:
  primary: "oklch(0.545 0.16 38)"
  primary-foreground: "oklch(0.985 0.008 75)"
  secondary: "oklch(0.946 0.025 58)"
  secondary-foreground: "oklch(0.39 0.115 38)"
  pine: "oklch(0.45 0.095 162)"
  pine-soft: "oklch(0.935 0.032 160)"
  pine-foreground: "oklch(0.31 0.075 162)"
  monsoon: "oklch(0.49 0.088 238)"
  monsoon-soft: "oklch(0.935 0.025 235)"
  ochre: "oklch(0.65 0.14 72)"
  ochre-soft: "oklch(0.95 0.042 78)"
  destructive: "oklch(0.53 0.195 24)"
  background: "oklch(0.976 0.008 78)"
  card: "oklch(0.996 0.003 78)"
  muted: "oklch(0.942 0.012 75)"
  foreground: "oklch(0.21 0.018 165)"
  muted-foreground: "oklch(0.47 0.018 165)"
  border: "oklch(0.888 0.014 75)"
  input: "oklch(0.835 0.016 75)"
  surface: "oklch(0.26 0.024 165)"
  surface-foreground: "oklch(0.965 0.008 78)"
  poster-terracotta: "oklch(0.47 0.125 36)"
  poster-pine: "oklch(0.37 0.072 162)"
  poster-bay: "oklch(0.39 0.075 220)"
  poster-ochre: "oklch(0.52 0.11 68)"
  poster-imperial: "oklch(0.38 0.082 14)"
  poster-espresso: "oklch(0.33 0.038 52)"
typography:
  display:
    fontFamily: "Fraunces, Georgia, serif"
    fontSize: "3.75rem"
    fontWeight: 600
    lineHeight: 1.06
    letterSpacing: "-0.025em"
  headline:
    fontFamily: "Fraunces, Georgia, serif"
    fontSize: "2.25rem"
    fontWeight: 600
    lineHeight: 1.12
    letterSpacing: "-0.02em"
  title:
    fontFamily: "Be Vietnam Pro, system-ui, sans-serif"
    fontSize: "1rem"
    fontWeight: 600
    lineHeight: 1.35
    letterSpacing: "-0.01em"
  body:
    fontFamily: "Be Vietnam Pro, system-ui, sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: 1.6
    letterSpacing: "0em"
  label:
    fontFamily: "JetBrains Mono, ui-monospace, monospace"
    fontSize: "0.75rem"
    fontWeight: 500
    lineHeight: 1.4
    letterSpacing: "0.08em"
rounded:
  sm: "6px"
  md: "8px"
  lg: "12px"
  xl: "16px"
spacing:
  xs: "4px"
  sm: "8px"
  md: "16px"
  lg: "24px"
  xl: "40px"
  2xl: "64px"
components:
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.primary-foreground}"
    rounded: "{rounded.lg}"
    height: "44px"
    padding: "0 20px"
  button-outline:
    backgroundColor: "{colors.card}"
    textColor: "{colors.foreground}"
    rounded: "{rounded.lg}"
    height: "44px"
    padding: "0 20px"
  stamp-tab:
    backgroundColor: "{colors.card}"
    textColor: "{colors.foreground}"
    rounded: "{rounded.md}"
    height: "36px"
    padding: "0 12px"
  stamp-tab-active:
    backgroundColor: "{colors.foreground}"
    textColor: "{colors.background}"
    rounded: "{rounded.md}"
    height: "36px"
    padding: "0 12px"
  card-editorial:
    backgroundColor: "{colors.card}"
    textColor: "{colors.foreground}"
    rounded: "{rounded.xl}"
    padding: "16px"
  input-search:
    backgroundColor: "{colors.card}"
    textColor: "{colors.foreground}"
    rounded: "{rounded.lg}"
    height: "44px"
    padding: "0 36px 0 40px"
---

# Design System: Đi Đâu

## Overview

**Creative North Star: "Sổ Tay Hành Trình" (Modern Vietnamese Field Guide & Transit Ticket)**

Đi Đâu bridges two distinct traveller moments: the editorial warmth of picking a weekend destination across Vietnam, and the operational clarity of following a time-blocked itinerary or reconciling a shared SePay group fund. The visual language draws directly from sunlit Vietnamese uncoated paper, kiln terracotta tile roofs, vintage train/bus ticket stubs, and café stamp cards — never generic blue-gray SaaS dashboards or tourist-brochure clichés.

At rest, surfaces sit flat on warm paper with hairline warm borders and crisp dashed ticket-stub dividers separating metadata, costs, and schedules. Editorial display serif headings give Vietnam's destination names character and warmth, while tabular monospace anchors every number — VND budgets, opening hours, rainfall millimeters, coordinates, and future VietQR transfer codes.

**Key Characteristics:**
- Warm uncoated paper ground (`Giấy Dó`) paired with kiln terracotta (`Ngói Đỏ`) and espresso-pine ink, transitioning to warm charcoal night ink (`Đêm Phố Cổ`) in dark mode.
- Expressive Vietnamese-first three-font system: **Fraunces** (editorial destinations), **Be Vietnam Pro** (UI & reading), and **JetBrains Mono** (money, time, coordinates, codes).
- Strict semantic color separation: highland pine for live/positive states, monsoon blue for climate/transit, lantern ochre for ratings, and terracotta exclusively for brand & primary actions.
- Bespoke regional topographic field-guide posters whenever curated hero photography is not yet present.

## Colors

The palette pairs warm sunlit neutrals with kiln terracotta as the single brand action voice and three dedicated semantic hues derived from Vietnam's landscape. Canonical OKLCH tokens live in `frontend/src/app/globals.css` and switch cleanly across system `prefers-color-scheme` and explicit `[data-theme="light" | "dark"]` overrides.

### Primary
- **Kiln Terracotta** (`primary`): Brand stamp, primary CTAs, active editorial eyebrows, hover link emphasis, and the logo mark background.
- **Warm Paper Cream** (`primary-foreground`): High-contrast ink on terracotta fills.

### Secondary
- **Terracotta Tint** (`secondary`, `secondary-foreground`): Soft warm accent backing for active filter tags, upcoming-feature stamps, and category badges.

### Tertiary (Semantic Accents)
- **Highland Pine** (`pine`, `pine-soft`, `pine-foreground`): Exclusively for live positive and seasonal states — *Open now*, *Ideal this month* badges, best-weather columns, and future reconciled SePay contributions.
- **Monsoon Blue** (`monsoon`, `monsoon-soft`): Reserved for rainfall bars, climate indicators, and upcoming transit segments.
- **Lantern Ochre** (`ochre`, `ochre-soft`): Reserved for Google Maps star ratings (★), temperature range markers, and food/market highlights.
- **Regional Poster Tones** (`poster-terracotta`, `poster-pine`, `poster-bay`, `poster-ochre`, `poster-imperial`, `poster-espresso`): Deep editorial grounds used exclusively inside `DestinationVisual` poster artwork when a destination has no curated `hero_image_url`.

### Neutral
- **Giấy Dó Paper** (`background`): Default light page canvas (`oklch(0.976 0.008 78)`), shifting to **Warm Charcoal Ink** (`oklch(0.165 0.01 155)`) in dark mode.
- **Crisp Card Sheet** (`card`): Elevated interactive surfaces (`PlaceCard`, `DestinationCard`, sticky Quick Dossier, filter bar inputs).
- **Warm Sandstone** (`muted`): Full-bleed section contrast bands (`Top places`, `SiteFooter`), disabled/preview insets, and skeleton loaders.
- **Espresso-Pine Ink** (`foreground` / `muted-foreground`): Primary and secondary typography — warm deep ink rather than sterile black or cool slate.
- **Warm Hairline** (`border` / `input`): 1px structural strokes and dashed `.ticket-divider` rules.

### Named Rules
**The Semantic Lane Rule.** Terracotta drives action, pine signals open/in-season/paid, monsoon signals rain/transit, and ochre signals ratings. Never recycle terracotta for *Open now* badges or rain bars.

**The Warm Ground Rule.** Neutral canvases and borders always carry warm paper/sandstone undertones (hue ~75–78 in light mode, warm ink hue ~155 in dark mode) — never cool blue-slate SaaS grays.

## Typography

**Display Font:** Fraunces (`--font-display`, fallback `Georgia, serif`) — subsets `latin`, `vietnamese`, weights `500`, `600`, `700`.
**Body Font:** Be Vietnam Pro (`--font-sans`, fallback `system-ui, sans-serif`) — subsets `latin`, `vietnamese`, weights `400`, `500`, `600`, `700`.
**Label/Mono Font:** JetBrains Mono (`--font-mono`, fallback `ui-monospace, monospace`) — subsets `latin`, `vietnamese`, weights `400`, `500`, `600`.

**Character:** Fraunces brings editorial softness and authentic Vietnamese diacritic craft to destination names and page titles; Be Vietnam Pro keeps UI chrome and reading copy razor-sharp; JetBrains Mono gives prices, durations, schedules, and coordinates the crisp precision of a printed transit ticket.

### Hierarchy
- **Display** (Fraunces 600, `2.25rem–3.75rem`, line-height `1.04–1.08`, tracking `-0.025em`): Home hero headline, destination cover titles, place detail `<h1>`.
- **Headline** (Fraunces 600, `1.5rem–2.25rem`, line-height `1.15`): Section titles (*All destinations*, *Top places*, *Weather by month*, *Opening hours*), card destination names (`1.25rem–1.875rem`).
- **Title** (Be Vietnam Pro 600, `1rem`, line-height `1.35`): Place card names, navigation items, drawer section headers.
- **Body** (Be Vietnam Pro 400, `0.875rem–1.125rem`, line-height `1.6`, max measure `54ch–65ch`): Subtitles, destination intros, editorial field notes, neighborhood descriptions.
- **Label / Data** (JetBrains Mono 500–600, `0.65rem–0.875rem`, `tabular-nums`): Eyebrow tags (`uppercase`, `0.08em–0.14em` tracking), VND amounts, durations, rainfall `mm`, rank stamps (`01`, `02`), coordinates, and future VietQR transfer memos.

### Named Rules
**The Vietnamese Diacritic Rule.** Every loaded font must natively support the `vietnamese` subset so stacked diacritics (e.g., *Đà Nẵng*, *Hội An*, *Thừa Thiên Huế*) never fall back to mismatched system glyphs.

**The Tabular Data Rule.** Every currency amount, rating, review count, rainfall total, duration, and schedule time must use `tabular-nums` (and `font-mono` for dense comparison strips and ticket dossiers).

## Layout

- **Container shell:** Centered `Container` primitive (`frontend/src/components/layout/Container.tsx`) with three widths — `sm` (`max-w-3xl`, error/404 cards), `md` (`max-w-5xl`), and `lg` (`max-w-6xl`, default page canvas) — with responsive horizontal gutters (`16px` mobile / `24px` tablet / `32px` desktop).
- **Editorial Home rhythm:** Asymmetric split hero (`1.45fr / 1fr` on `lg+`) pairing headline + seasonal spotlight ticket card → search & region/season filter bar → `1.55fr / 1fr` 1+2 featured bento showcase → 4-column (`xl`) visual destination grid.
- **Destination Overview rhythm:** Split magazine cover (`1.05fr / 1.1fr`) → 4-column dashed-divider At-a-Glance dossier strip → scrollable section jump nav → editorial intro + upcoming itinerary preview → 12-column climate chart (`WeatherStrip`) → full-bleed warm sandstone `Top places` band → 3-column numbered neighborhood cards.
- **Places Browser rhythm:** Compact sticky toolbar (`top: 64px`, `backdrop-blur-md`) combining horizontal category stamp tabs with a right-aligned `Open now` switch, `Filters` drawer (`Sheet`), and `Sort` select → 2-column responsive `PlaceCard` grid.
- **Place Detail rhythm:** Clean full-width editorial header → 2-column asymmetric split (`1.45fr` photos, field note, hours, map / `0.9fr` sticky `top: 96px` Quick Dossier ticket card).

## Elevation & Depth

Surfaces are **flat and hairline-bordered by default**, separating foreground from background through warm tonal layering (`background` → `muted` → `card`) rather than persistent drop shadows. Depth appears only as quiet state feedback on hover lift or sticky overlays.

### Shadow Vocabulary
- **Card Resting Hairline** (`shadow-2xs` + `1px solid var(--border)`): Subtle lift on featured ticket cards, search input, and sticky Quick Dossier.
- **Interactive Card Hover** (`0 14px 30px -18px color-mix(in oklch, var(--foreground) 28%, transparent)` + `translateY(-2px)`): Applied on clickable destination and place cards on hover, paired with a 40% terracotta border accent.
- **Sticky Glass Bar** (translucent warm paper at 85%–92% opacity + medium backdrop blur + hairline border): Global `SiteHeader` and sticky `PlaceFilters` toolbar.

### Named Rules
**The Flat-By-Default Rule.** Static containers never float on heavy shadows; use `1px solid var(--border)` and tonal warm paper contrast at rest, reserving soft elevation for interactive hover and modal drawers.

## Shapes

The system intentionally contrasts **soft architectural containers** with **crisp stamp-like controls**, replacing uniform pill-everything styling:

- **Outer cards, photo frames, and ticket dossiers:** Generously rounded (`16px` / `rounded-2xl`) with `10px` inner frame padding around visual posters and photos (`12px` / `rounded-xl` inner media) to create a subtle matted-print border.
- **Primary actions & inputs:** Confident architectural corners (`12px` / `rounded-xl`, `44px` height).
- **Filter tabs, tag stamps, language switch, and status badges:** Crisp ticket-stamp corners (`6px–8px` / `rounded-md` to `rounded-lg`) rather than full pills.
- **Ticket-stub dividers (`.ticket-divider`):** `1px dashed var(--border)` used inside cards, dossiers, footers, and upcoming itinerary/SePay slips to separate narrative content from operational metadata.

## Components

### Buttons
- **Shape:** Architectural rectangle (`12px` radius, `44px` default CTA height).
- **Primary:** Kiln terracotta background (`primary`), warm cream text (`primary-foreground`), semibold `14px`.
- **Outline / Secondary:** Crisp white/card surface (`card`), `1px solid var(--border)`, dark ink text (`foreground`); transitions border toward 40% kiln terracotta on hover.
- **Focus:** `2px–3px` terracotta focus ring at 50% opacity.

### Chips & Stamp Tabs
- **Style:** `8px` radius (`rounded-lg`), `36px` height, `1px solid var(--border)`, `card` background.
- **State:** Selected category/region tabs invert to high-contrast ink (`foreground` background, `background` text); selected multi-select filter tags shift to terracotta tint (`secondary` background, `primary` border, check icon).
- **Status Badges:** Compact `6px` radius (`rounded-md`) with a leading `6px` status dot — highland pine (`pine-soft` / `pine-foreground`) for *Open now* / *In season*, muted sandstone for *Closed*.

### Cards / Containers
- **Corner Style:** `16px` outer radius (`rounded-2xl`) with `12px` (`rounded-xl`) inset media.
- **Background & Border:** `card` surface + `1px solid var(--border)`.
- **Internal Structure:** Media frame or visual thumbnail paired with clean vertical hierarchy and a `.ticket-divider` dashed footer carrying tabular metadata (price, duration, place count, CTA arrow).

### Inputs / Fields
- **Style:** `12px` radius (`rounded-xl`), `44px` height, `card` background, `1px solid var(--border)`, subtle `shadow-2xs`, leading search icon and inline clear (`×`) button.
- **Focus:** Terracotta caret (`caret-color: var(--primary)`) and ring highlight.

### Navigation
- **Header (`SiteHeader`):** Sticky `64px` translucent bar (85% warm paper with medium backdrop blur) housing `<BrandWordmark />`, active `Explore` link, non-competing upcoming itinerary note, `ThemeToggle`, and segmented `VI | EN` `LanguageSwitch`.
- **Filters (`PlaceFilters`):** Single sticky row with horizontally scrollable category stamps on mobile, inline `Open now` switch, right-side shadcn `Sheet` drawer for `Price` + `Good for` tags, and `Sort` select.

### Signature Components
- **`DestinationVisual` (Field-Guide Travel Poster):** Renders curated destination photography when `hero_image_url` is available, or generates a collectible regional Risograph-style SVG poster (`karst`, `highland`, `coast`, `heritage`, `delta`, `city`) using semantic `poster-*` tokens, an inset stamp border, monospace latitude/longitude coordinates, and Fraunces display title watermark.
- **`WeatherStrip` (12-Month Climate Chart):** Displays all 12 months with proportional floating min–max temperature range bars above monsoon-blue rainfall bars, highland pine tinting on `best_months`, and an active ring on the current month.
- **Sticky Quick Dossier (`PlaceDetail` aside):** Ticket-stub side card pairing a 2-column monospace fact grid (duration, best time of day, ticket, average spend), address, primary Google Maps CTA, and dashed trip-addition slot.

## Do's and Don'ts

### Do:
- **Do** use semantic CSS variables from `globals.css` (`bg-card`, `text-pine-foreground`, `bg-monsoon`, `fill-ochre`) — never hardcode raw hex/RGB utility classes in components.
- **Do** reserve Fraunces (`font-display`) for destination names, hero headlines, and section headings, and JetBrains Mono (`font-mono tabular-nums`) for VND amounts, durations, schedules, coordinates, and VietQR codes.
- **Do** keep `PlacePhotos` lazy-loaded after the primary image so Google Places Photo API calls stay within budget.
- **Do** highlight live positive states (*Open now*, *In season*, future *Paid / Reconciled*) with `pine-soft` / `pine` + a `6px` status dot.
- **Do** reuse `.ticket-divider` (`1px dashed var(--border)`) for upcoming Epic 2 itinerary day totals and Epic 6–7 SePay VietQR slips so new modules inherit the same signature craft.

### Don't:
- **Don't** regress backgrounds or borders to cool blue-gray SaaS neutrals or pure `#000000` dark mode.
- **Don't** make every button, filter tab, and badge a full pill (`rounded-full`) — keep architectural `12px` CTAs and `6px–8px` stamp tabs.
- **Don't** render text-only boxes for destinations or icon-only squares for places when photography or `DestinationVisual` poster artwork can carry visual identity.
- **Don't** put heavy drop shadows on static cards or stack 3+ full-width filter rows above the place list.
- **Don't** hide or omit Google Maps attribution next to ratings or opening hours.
