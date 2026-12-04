---
name: Lumen
description: A product-photo and banner studio for retail shops, framed as the stall's market price board.
colors:
  daylight: "#efefec"
  surface: "#fbfbf9"
  surface-2: "#f4f4f1"
  ink: "#1c2422"
  muted: "#56605d"
  line: "rgb(28 36 34 / 0.12)"
  slate: "#1d2826"
  slate-2: "#25322f"
  slate-hover: "#2c3a37"
  chalk: "#f3f1e8"
  chalk-muted: "#b8c0b9"
  chalk-yellow: "#f1cf5b"
  chalk-yellow-ink: "#6f5200"
  chalk-yellow-soft: "rgb(241 207 91 / 0.28)"
  market-tag: "#e2563d"
  danger: "#b3261e"
  danger-soft: "rgb(179 38 30 / 0.08)"
  success: "#22704b"
  success-soft: "rgb(34 112 75 / 0.1)"
typography:
  display:
    fontFamily: "Barlow Condensed, Arial Narrow, sans-serif"
    fontSize: "2.75rem"
    fontWeight: 600
    lineHeight: 1
    letterSpacing: "-0.025em"
  figure:
    fontFamily: "Barlow Condensed, Arial Narrow, sans-serif"
    fontSize: "2.25rem"
    fontWeight: 600
    lineHeight: 1
    fontFeature: "\"tnum\", \"lnum\""
  sign:
    fontFamily: "Barlow Condensed, Arial Narrow, sans-serif"
    fontSize: "1.6rem"
    fontWeight: 600
    lineHeight: 1
    letterSpacing: "0.025em"
  title:
    fontFamily: "Be Vietnam Pro, system-ui, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 600
    lineHeight: 1.55
    letterSpacing: "-0.025em"
  body:
    fontFamily: "Be Vietnam Pro, system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.43
  label:
    fontFamily: "Be Vietnam Pro, system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 500
    lineHeight: 1.43
  caption:
    fontFamily: "Be Vietnam Pro, system-ui, sans-serif"
    fontSize: "0.75rem"
    fontWeight: 400
    lineHeight: 1.33
rounded:
  md: "6px"
  lg: "8px"
  xl: "12px"
  full: "9999px"
spacing:
  xs: "6px"
  sm: "12px"
  md: "16px"
  lg: "20px"
  xl: "40px"
  rail: "264px"
components:
  button-primary:
    backgroundColor: "{colors.slate}"
    textColor: "{colors.chalk}"
    typography: "{typography.label}"
    rounded: "{rounded.lg}"
    padding: "0 16px"
    height: "40px"
  button-primary-hover:
    backgroundColor: "{colors.slate-hover}"
  button-secondary:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.ink}"
    rounded: "{rounded.lg}"
    padding: "0 16px"
    height: "40px"
  button-secondary-hover:
    backgroundColor: "{colors.surface-2}"
  button-danger:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.danger}"
    rounded: "{rounded.lg}"
    padding: "0 16px"
    height: "40px"
  button-danger-hover:
    backgroundColor: "{colors.danger-soft}"
  button-ghost:
    textColor: "{colors.muted}"
    rounded: "{rounded.lg}"
    padding: "0 16px"
    height: "40px"
  button-ghost-hover:
    backgroundColor: "{colors.surface-2}"
    textColor: "{colors.ink}"
  input:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.lg}"
    padding: "0 12px"
    height: "40px"
  card:
    backgroundColor: "{colors.surface}"
    rounded: "{rounded.xl}"
    padding: "20px"
  badge-neutral:
    backgroundColor: "{colors.surface-2}"
    textColor: "{colors.muted}"
    typography: "{typography.caption}"
    rounded: "{rounded.full}"
    padding: "2px 10px"
  badge-accent:
    backgroundColor: "{colors.chalk-yellow-soft}"
    textColor: "{colors.chalk-yellow-ink}"
    typography: "{typography.caption}"
    rounded: "{rounded.full}"
    padding: "2px 10px"
  nav-item:
    textColor: "{colors.chalk-muted}"
    rounded: "{rounded.md}"
    padding: "0 12px"
    height: "40px"
  nav-item-active:
    backgroundColor: "rgb(243 241 232 / 0.1)"
    textColor: "{colors.chalk}"
  board-figure:
    textColor: "{colors.chalk-yellow}"
    typography: "{typography.figure}"
---

# Design System: Lumen

## Overview

**Creative North Star: "The Market Price Board"**

Lumen is framed like a market stall. A green-black slate rail runs down the left edge and carries the day's numbers in chalk: the Lumen wordmark, the open shop lettered as the stall's sign, navigation, then the "Hôm nay" board. Each board row puts a label on the left and a large condensed tabular figure on the right, with hairline chalk rules between rows instead of padded cards. Chalk yellow marks what is live: the current nav item's icon, pending and spend figures, the spend bar. Market-tag red appears only when something is wrong, such as spend close to the budget cap or a figure that failed to load.

The work area sits on a neutral daylight grey (`daylight`), so product photos are judged in true colour. The chrome stays out of the photos' way: hairline borders, near-white surfaces, one quiet ambient shadow. Page titles use the board's condensed voice; everything else uses Be Vietnam Pro, which sets Vietnamese diacritics cleanly. The tone is dense and matter-of-fact: a working tool for shop staff, not a showroom.

Lumen has its own identity. A shop's brand (logo, colours, fonts) appears only in content, such as banner previews and generated images, never in Lumen's tokens or chrome. The board world rejects both the grey SaaS sidebar and the navy-and-gold luxury rail it replaced.

**Key Characteristics:**
- Slate rail (264px) with chalk type; daylight-grey work area.
- Condensed tabular figures for live numbers and page titles.
- One live accent (chalk yellow); market-tag red only for alerts.
- Hairline rules for density; no glows, no gradients in chrome.
- Light and dark themes follow the OS (`prefers-color-scheme`).

## Colors

A low-chroma green-black slate and chalk pairing, one warm chalk-yellow accent, and a red that appears only for warnings.

### Primary
- **Slate** (`slate`): the rail, the login brand panel, the active review tab, and the primary button fill in light mode. `slate-2` is the raised board tone; `slate-hover` darkens primary buttons on hover. In dark mode the primary action inverts to chalk-on-slate ink (`#ecebe4` fill, `#1d2826` text) while the rail deepens to `#0d1211`.
- **Chalk** (`chalk`): all type on slate. **Chalk Muted** (`chalk-muted`) handles secondary rail text (board labels, role, captions) and stays at 4.5:1 or better on slate.

### Secondary
- **Chalk Yellow** (`chalk-yellow`): live values on slate (pending count, spend, the active "Đang tạo" figure), the active nav icon, the spend meter, the avatar disc, the wordmark's full stop, text selection, and selected segmented options. It is a fill and a figure colour on dark grounds only.
- **Chalk Yellow Ink** (`chalk-yellow-ink`): the same accent as text on light grounds (inline links such as "Xem tất cả", accent badges, icon tiles). It passes AA on daylight and surface. In dark mode it becomes chalk yellow itself.
- **Chalk Yellow Soft** (`chalk-yellow-soft`): accent badge and icon-tile backgrounds, and the 4px input focus halo.

### Tertiary
- **Market Tag Red** (`market-tag`): on slate only. Used for the spend figure and spend bar above 85% of budget, and for the "—" a board figure shows when it fails to load.

### Neutral
- **Daylight** (`daylight`): page background. A warm-neutral grey chosen so product colour reads true.
- **Surface** (`surface`): cards, lists, inputs, secondary buttons. **Surface 2** (`surface-2`): hover rows, ghost-button hover, skeletons, image wells.
- **Ink** (`ink`): body text and headings. **Muted** (`muted`): descriptions, hints, placeholders.
- **Line** (`line`): every hairline border and divider in the work area. On slate, the matching rule is chalk at 15% opacity.
- **Danger / Success** (`danger`, `success`, with `-soft` fills): form errors, alert tiles, status badges in the work area.

### Named Rules
**The Live Value Rule.** Chalk yellow means "current or live". It marks the active nav item, today's figures and the spend meter, and it is not used for decoration or emphasis.

**The Tag Red Rule.** Market-tag red is reserved for trouble on the board (near the budget cap, failed to load). A healthy board shows no red.

**The Content Owns the Brand Rule.** A shop's colours (for example the Trần Vàng navy `#0e243d` and gold `#cf9c51` in banner previews) appear only inside content previews as hard-coded content values. They never become tokens or chrome.

## Typography

**Display Font:** Barlow Condensed (with Arial Narrow, sans-serif), weights 500–700, Latin and Vietnamese subsets
**Body Font:** Be Vietnam Pro (with system-ui, sans-serif), weights 400–700, Latin and Vietnamese subsets

**Character:** A condensed, upright board voice for numbers and titles, paired with a clear humanist sans for working UI. The condensed face does the shouting and the sans does the reading.

### Hierarchy
- **Display** (600, 2.25rem rising to 2.75rem at md, line-height 1, tracking -0.025em): page titles in PageHeader, the login heading (up to 3rem on the brand panel).
- **Figure** (600, 2.25rem, line-height 1, tabular lining numerals): board figures on the rail. Drops to 1.9rem on viewports under 760px tall, and to 1.25rem in the mobile board strip.
- **Sign** (600, 1.6rem, uppercase, tracking 0.025em): the workspace name lettered as the stall sign. 1.125rem in the mobile bar.
- **Title** (Be Vietnam Pro 600, 1.125rem, tracking -0.025em): SectionTitle headings. The "Hôm nay" board header uses Barlow Condensed at this size.
- **Body** (400, 0.875rem, line-height 1.43): descriptions, list detail, inputs. Supporting paragraphs cap at 65–70ch.
- **Label** (500, 0.875rem): field labels (always above the control), list item titles; buttons use 600.
- **Caption** (400–500, 0.75rem): hints, badges, file names, board sub-lines.

### Named Rules
**The Board Voice Rule.** Barlow Condensed is used for figures, page titles, the wordmark and the stall sign. Body copy, labels and controls are always Be Vietnam Pro.

**The Tabular Rule.** Every figure that changes (counts, money, dates on the board) is set with tabular lining numerals, so the figures stay aligned on one column.

## Layout

Desktop puts a fixed 264px slate rail on the left (16px horizontal and 20px vertical padding, 20px gaps between blocks). Content sits to the right in a centred column of at most 72rem, with 16 / 24 / 40px side padding at mobile / sm / lg and 32–40px top padding. Pages stack sections with 40px gaps. Each section stacks its title and body with 12px gaps; 16px grid gutters separate media tiles.

On viewports under 760px tall, the rail tightens: nav rows go from 40px to 32px, board rows from 10px to 6px vertical padding, and figures shrink. Below lg, the rail becomes a sticky 56px slate bar (wordmark, stall sign, menu button) with the board collapsed into a one-line chalk strip beneath it. The menu opens the nav, a compact board and the account inline.

The board is dense on purpose: rows are separated by hairline rules, not padding or cards. Work-area lists use the same idea: one bordered container with dividers, rather than a stack of separate cards.

Media grids run 2 columns on mobile and 4 at md; image wells keep the source aspect ratio.

## Elevation & Depth

Mostly flat, with tonal layering. Depth comes from the slate/daylight split, from surface over daylight, and from hairline borders. A single ambient shadow sits under cards and media tiles, and a deeper one is used only for a hover lift on clickable media.

### Shadow Vocabulary
- **Card** (`box-shadow: 0 1px 2px rgb(28 36 34 / 0.06), 0 10px 24px -14px rgb(28 36 34 / 0.24)`): Card component and media tiles, always paired with a hairline border.
- **Lift** (`box-shadow: 0 2px 4px rgb(28 36 34 / 0.07), 0 18px 36px -16px rgb(28 36 34 / 0.34)`): hover state of clickable media tiles, together with a 2px rise.
- Dark mode swaps both for black-based equivalents (0.3/0.6 and 0.35/0.7 alpha).

### Named Rules
**The Chalk Doesn't Glow Rule.** Nothing on the slate rail has a shadow, glow or gradient. Hierarchy on slate comes from size, chalk tone and yellow only.

## Shapes

Gently rounded and consistent by role: cards, lists and media tiles 12px; controls, alerts and image previews 8px; rail items, icon tiles and segmented tabs 6px; badges, avatars and the spend meter fully round. Borders are 1px hairlines (`line` on light, chalk at 10–15% on slate). The board itself has no corners; it is ruled lines on slate.

## Components

### Buttons
Solid and quiet: 40px tall, 8px corners, 600-weight 0.875rem label, 16px side padding, and a 1px press-down on `:active`.
- **Primary:** slate fill with chalk text in light mode (chalk fill with slate text in dark mode); darkens on hover.
- **Secondary:** surface fill, hairline border; on hover the border warms toward chalk yellow (60%) and the fill shifts to surface 2.
- **Danger:** secondary shape with danger text; danger-soft fill on hover.
- **Ghost:** muted text, no border; surface 2 on hover.
- **Disabled:** 50% opacity, no press.
- Links that act as primary buttons use the same primary styling.

### Chips / Badges
- **Style:** pill, 0.75rem medium text, 2px × 10px padding, 1px inset ring.
- **Tones:** neutral (surface 2 / muted), accent (chalk-yellow soft / chalk-yellow ink, used for scenes and layouts), success, danger.

### Cards / Containers
- **Corner Style:** 12px.
- **Background:** surface on daylight.
- **Shadow Strategy:** Card shadow at rest; Lift on hover for clickable media only.
- **Border:** 1px `line`.
- **Internal Padding:** 20px; list rows 16px × 20px; media captions 12px.
- **Empty states:** a bordered surface paragraph with inline links; a dashed border for areas that are not filled yet.

### Inputs / Fields
- **Style:** 40px high, 8px corners, surface fill, hairline border, 12px side padding; label above (0.875rem medium), hint or error below (0.75rem).
- **Hover:** border goes to ink at 25%.
- **Focus:** border goes to ink at 50%, plus a 4px chalk-yellow-soft halo.
- **Error:** message in danger, `aria-invalid` set. Alerts are an 8px-rounded danger-soft block with a danger/30 border.

### Navigation
- **Rail items:** 40px rows, 6px corners, 0.94rem Be Vietnam Pro, 19px Phosphor icons. Default chalk-muted; hover chalk on chalk/5% fill; active is chalk, semibold, on a chalk/10% fill with a filled icon in chalk yellow.
- **Mobile:** sticky slate bar with the wordmark, stall sign and menu toggle; the board strip stays visible while the menu is closed.

### The Price Board (signature)
The "Hôm nay {date}" block on the rail. It is a definition list of three ruled rows: Chờ duyệt (links to review, yellow), Đang tạo (yellow and pulsing while non-zero, chalk when idle), and Chi phí tháng (yellow, or tag red above 85% of budget) with a 4px meter and a "trên trần $x" caption. When a figure's value changes, it turns over with a 380ms drop-in (`tick`: 35% drop, 2px blur clearing, ease-out-expo). A failed read shows a tag-red "—" that retries when clicked; it never shows a silent ellipsis.

### Wordmark
"Lumen" in Barlow Condensed bold, chalk, with a chalk-yellow full stop. It always sits on slate; on the mobile login it gets its own small slate plate.

### Motion
Page content enters with `rise` (420ms, 6px, cubic-bezier(0.16, 1, 0.3, 1)). Board figures use `tick`. Under reduced motion, all animation stops and only colour/opacity transitions remain.

## Do's and Don'ts

### Do:
- **Do** put live numbers on the slate rail in Barlow Condensed with tabular numerals, label left and figure right, separated by chalk/15% hairlines.
- **Do** keep the work area on daylight grey (`#efefec`) with surface cards, so product photos read in true colour.
- **Do** use chalk yellow for live or current state only, and switch to chalk-yellow ink (`#6f5200`) whenever the accent is text on a light ground.
- **Do** put labels above controls and keep controls at 40px with 8px corners; cards and lists at 12px.
- **Do** show a failed value as a visible, retryable state on the board.
- **Do** keep shop branding inside content previews, hard-coded as content.

### Don't:
- **Don't** put shop brand colours, logos or fonts into Lumen tokens or chrome.
- **Don't** add glows, gradients or shadows to the slate rail or Lumen chrome; gradients belong only to shop content previews.
- **Don't** use market-tag red for anything except a board alert, or chalk yellow as decoration.
- **Don't** set body copy, labels or controls in Barlow Condensed.
- **Don't** use chalk yellow (`#f1cf5b`) as text on daylight or surface; it fails contrast there.
