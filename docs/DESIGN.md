# Dashboard design guide

The NestNAS dashboard is designed for people who have never configured a NAS. Use quiet surfaces, one clear primary action, plain language and familiar controls. Every screen should work in both themes and at phone and desktop widths.

**Source of truth:** [`internal/web/index.html`](../internal/web/index.html), especially its `:root` tokens and the later `product look` overrides. The later rules win in the CSS cascade. Read the [brand, theme and security rules](../AGENTS.md) before making changes.

## Contents

- [Colour and themes](#colour-and-themes)
- [Typography](#typography)
- [Spacing and shape](#spacing-and-shape)
- [Component reference](#component-reference)
- [Build a settings row](#build-a-settings-row)
- [Responsive behaviour and accessibility](#responsive-behaviour-and-accessibility)
- [Design rules](#design-rules)

## Colour and themes

Settings > Appearance offers Auto, Light and Dark. Dark is the base CSS palette; Auto follows the device's colour preference, and explicit themes set `data-theme` on the document root. Use `var(--token)` rather than literal colours so both themes work automatically.

![Paired dark and light swatches for the dashboard CSS tokens](design/colour-swatches.svg)

Translucent swatches are shown over `--panel`; the final colour depends on the surface beneath them. HEX and RGBA values below are the actual source values, not colours sampled from screenshots.


### Surfaces and text

| Token | Dark | Light | Use |
| --- | --- | --- | --- |
| `--bg` | `#05080c` | `#f5f8fc` | Page background |
| `--panel` | `#0a0f15` | `#ffffff` | Cards and sidebar |
| `--panel2` | `#0f161e` | `#eef3f8` | Secondary surfaces, inputs and gallery tiles |
| `--line` | `#1a2430` | `#d5e0eb` | Dividers, outlines and tracks |
| `--text` | `#e8f1f8` | `#0d1722` | Primary readable text |
| `--mute` | `#8da2b5` | `#47596b` | Supporting text and inactive icons |
| `--dim` | `#5a6c7d` | `#5b6e82` | Low-emphasis labels and placeholders |

### Interaction and status

| Token | Dark | Light | Use |
| --- | --- | --- | --- |
| `--accent` | `#6dc8ff` | `#005fa3` | Primary actions, focus and active navigation |
| `--ink` | `#03121c` | `#ffffff` | Text/icons on accent-filled controls |
| `--tint` | `rgba(109,200,255,.13)` | `rgba(0,95,163,.11)` | Selected and hovered surfaces |
| `--ok` | `#6fe3c1` | `#0b7a5c` | Success, security badges and positive states |
| `--bad` | `#ff7a8a` | `#c62839` | Errors and destructive actions |
| `--bad-tint` | `rgba(255,122,138,.14)` | `rgba(198,40,57,.12)` | Destructive hover background |
| `--bad-bd` | `rgba(255,122,138,.35)` | `rgba(198,40,57,.35)` | Destructive status outline |
| `--ok-tint` | `rgba(111,227,193,.10)` | `rgba(11,122,92,.10)` | Positive status background |
| `--ok-bd` | `rgba(111,227,193,.28)` | `rgba(11,122,92,.28)` | Positive status outline |
| `--accent-bd` | `rgba(109,200,255,.36)` | `rgba(0,95,163,.35)` | Subtle accent outline |
| `--peach` | `#8fb4ff` | `#2b5cb8` | Image file icons and intermediate gauge states |
| `--teal` | `#7fe6d9` | `#0d7377` | Video file icons |
| `--terra` | `#ff8fa3` | `#b8324f` | PDF file icons |
| `--orange` | `#ff9a3c` | `#9e4700` | Upload/drive-write charts and non-critical alerts |
| `--warn` | `#e0b050` | `#8a5000` | Reserved warning tone |

### Overlays

| Token | Dark | Light | Use |
| --- | --- | --- | --- |
| `--viewer-bg` | `rgba(5,8,12,.99)` | `rgba(245,248,252,.99)` | Media viewer backdrop |
| `--vnav-bg` | `rgba(232,241,248,.12)` | `rgba(13,23,34,.10)` | Viewer navigation button background |
| `--vnav-fg` | `#ffffff` | `#0d1722` | Viewer navigation button foreground |
| `--glass` | `rgba(8,12,18,.76)` | `rgba(255,255,255,.84)` | Toast and overlay surfaces |
| `--navbg` | `rgba(8,12,18,.96)` | `rgba(255,255,255,.95)` | Floating navigation and selection bar |

### Legacy background effects (do not reuse)

| Token | Dark | Light | Use |
| --- | --- | --- | --- |
| `--orb1` | `rgba(109,200,255,.13)` | `rgba(0,95,163,.09)` | Dormant first background gradient |
| `--orb2` | `rgba(70,110,255,.08)` | `rgba(43,92,184,.06)` | Dormant second background gradient |
| `--orb3` | `rgba(60,220,200,.06)` | `rgba(11,122,92,.05)` | Dormant third background gradient |

`--shadow` is the overlay shadow (`0 24px 60px rgba(0,0,0,.6)` in dark, `0 16px 40px rgba(13,23,34,.10)` in light). `--grain` is `.04` / `.02`, but the grain and gradient pseudo-elements are disabled by the product-look override. Do not reintroduce them. `--ease` is `cubic-bezier(.2,.8,.2,1)`.

## Typography

Geist and Geist Mono are embedded, self-hosted variable fonts (weight 100–900). The dashboard's normal interface is Geist. Geist Mono is still available for actual code, commands and keys. The legacy `--serif` and `--ital` aliases point to `--sans`; they are not separate typefaces, and display headings are not italic.

| Text role | Selector | Effective size / weight / line height |
| --- | --- | --- |
| Page title | `.ph h1`, `.auth h1` | 26px / 650 / 1.25 |
| Storage value | `.big b` | 30px / 650 / 1.1 |
| Tile value | `.tile .v` | 24px / 650 / 1.2 |
| Card title | `.ch h3` | 16px / 600 / 1.3 |
| Body | `body` | 15px / 400 / 1.55 (16px on phones) |
| Button | `button` | Inherits size; weight 500 |
| Settings description | `.trow span`, `.small` | 13px; supporting text uses `--mute` |
| Field label | `label` | 13px / 500 / 1.3 |
| Table / metric label | `.fhead`, `th`, `.k` | 12.5px / 500 / 1.3 |
| Status label | `.pill`, `.chip` | 12px / 600 or 500 |
| Code block | `pre` | Geist Mono, 12.5px / 1.6 |

`.mono`, `.crumbs`, `.fsz`, `.fdt` and related selectors actually use Geist with tabular numerals after the product-look override. Keep numeric readings aligned, but do not introduce monospaced styling for ordinary prose.

## Spacing and shape

There is no formal spacing-token variable. Reuse the existing component values rather than inventing a new scale.

![Schematic of card spacing and effective corner radii](design/spacing.svg)

| Pattern | Existing spacing | Radius |
| --- | --- | --- |
| `.card` | 22px padding; 16px bottom margin | 14px |
| `.store` storage card | 24px 28px padding; 26px grid gap | 14px (from `.card`) |
| `.ch` card header | 12px gap; 6px bottom margin | Icon tile: 9px |
| `.trow` setting | 14px vertical padding; 16px gap | Row has a divider, not a separate box |
| `button` | 10px 18px padding; 8px gap | 10px |
| `.ib` icon button | 34px square; zero padding | 8px |
| `input`, `select` | 11px 14px padding (select has 34px right padding) | 10px |
| `.toolbar` | 8px gap; wraps | No container radius |
| `.drop` upload target | 16px padding; 10px gap | 18px |
| `.sw` switch | 46px x 26px; 18px thumb | 99px track; round thumb |
| `.chip`, `.pill`, `.toast` | Component-specific compact padding | 999px |
| `.gcard`, `.selbar` | Gallery / selection-specific spacing | 18px |

The spacing above is for wider screens. At 640px and below it is tighter: `.card` has 18px padding and a 12px bottom margin, `.store` has 18px padding and a 16px gap, and `.trow` has a 10px gap.

The common card, button and input values above reflect the final cascade, not the larger radii declared earlier in the file. Keep related controls within a card instead of nesting extra decorated panels.

## Component reference


### Files page and cards

The storage card combines `.card.store`, `.ring`, `.big`, `.chips` and `.chip`. Use `.card` with `.ch` for a reusable section header and `.toolbar` for related actions. The accent-filled primary button is a normal `button`; secondary actions use `.ghost` and destructive actions `.danger`.

![Empty test Files dashboard in dark theme](design/files-dark.png)

![Empty test Files dashboard in light theme](design/files-light.png)

![Storage card, with storage ring, value and status chips](design/card-dark.png)

### Settings rows and toggle switches

`.trow` separates a setting with a top border. Place a short bold label and a plain-English description in the left column. The `.sw` control uses `.on` when enabled; the thumb moves and takes the accent colour. Use `role="switch"`, a clear `aria-label`, and `aria-checked` that matches the state.

![Daily snapshots row and its switch](design/settings-row.png)

Detail cropped from the repository’s existing [Snapshots screenshot](../assets/screenshots/snapshots.png).

### Icon buttons and file actions

`.ib` styles a standalone icon button. Use the built-in `ico()` helper (`.ic` SVG), a descriptive `aria-label` and `title` where useful. `.ib.bad` identifies destructive icon actions. File row actions sit in `.acts`; they are visible on hover or keyboard focus and adapt to touch devices.

![Notifications icon button in the dashboard header](design/icon-buttons.png)

### Toasts and feedback

`toast(message)` creates a `.toast` using `textContent`, fixed near the bottom of the viewport, and removes it after 3.5 seconds. It uses `--glass`, `--text`, `--line` and `--shadow`, with a 999px radius and 12px 20px padding. On phone/tablet layouts it sits above the bottom navigation. Use `guard()` on asynchronous action handlers to report failures through the same mechanism. Keep messages short and factual.

![Schematic of the toast component with a sample message](design/toast.svg)

Illustrative reference, not a live screenshot.


## Build a settings row

Start with the existing markup pattern. This example illustrates the appearance of an enabled switch; it is not a new setting or a complete event handler.

```html
<section class="card">
  <div class="ch"><h3>Snapshots</h3></div>
  <div class="trow">
    <div>
      <b>Daily snapshots</b>
      <span>Keep a snapshot each day.</span>
    </div>
    <button class="sw on" type="button" role="switch"
      aria-checked="true" aria-label="Daily snapshots"></button>
  </div>
</section>
```

In the actual dashboard, derive `.on` and `aria-checked` together from the real state, wire the action through `guard()`, and update the view only when the operation succeeds. Escape user-provided text with `esc()` when building HTML strings. For failure feedback, use `toast()`; do not inject raw HTML into a toast.

## Responsive behaviour and accessibility

- At 901px and above, navigation is a fixed 248px desktop sidebar. At 900px and below, navigation moves to the floating bottom bar; main content and toasts leave space for it.
- At 640px and below, body and inputs use 16px text, and buttons and icon buttons have at least 44px mobile targets. Coarse-pointer rules also enlarge touch controls at wider sizes; preserve these rules and the switch's expanded invisible hit area.
- Use real buttons with a visible keyboard focus outline (`:focus-visible`). Maintain accessible names and meaningful state, not colour alone. Keep the current reduced-motion handling.
- Use wrapping toolbars, `min-width:0` on flexible text, and existing `.tscroll` or `.stack` patterns for long tables. Avoid clipped or horizontally overflowing content.
- Check both themes at 360px, 810px and 1280px, as used by the browser checks in [`tests/ui/check.js`](../tests/ui/check.js). See the [contribution guide](../.github/CONTRIBUTING.md#dashboard-checks) for commands. Check contrast and keyboard navigation on any newly added controls.

## Design rules

| Do | Don't |
| --- | --- |
| Use `var(--accent)`, `var(--panel)` and the other existing tokens. | Hard-code a new palette or only test dark mode. |
| Use Geist, plain headings and direct, factual labels. | Add a display font, emojis, grain, glow or decorative gradients. |
| Reuse `.card`, `.trow`, `.sw`, `.ib`, `.toolbar` and `toast()`. | Duplicate existing styles or pull in CSS/JS libraries. |
| Use `ico()` and the existing embedded nest mark. | Edit generated logo files by hand or introduce a competing icon style. |
| Keep UI in the single `internal/web/index.html` file and use vanilla JavaScript. | Add a separate frontend build, bundler or runtime dependency. |
| Render dynamic text safely with `esc()` or `textContent`; use `guard()` for actions. | Insert unescaped user data into `innerHTML` or ignore action errors. |
| Use dedicated test files and anonymised screenshots. | Publish real file names, personal photos, addresses, QR codes or credentials. |

Before opening a PR, review the [contribution workflow](../.github/CONTRIBUTING.md) and confirm your change matches the existing design in both themes.
