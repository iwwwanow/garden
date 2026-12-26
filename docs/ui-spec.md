# UI Specification — Garden of the Goddess of Flowers

> Game logic: `docs/game-logic.md` | Routes and architecture: `docs/planning.md`

---

## Design System

**Style:** Kumo design system (`@cloudflare/kumo` 2.22.0) + approved "Botanical garden" direction on the UIU palette and typography (`iwwwanow_uiu`); Kumo components remain the foundation, semantic tokens are overridden in the presentation layer
**Palette:** UIU blue accent `#009bff` (hover `#0040ff`), UIU light-grey surfaces and neutrals; green/orange/red only for statuses (success/warning/danger), not for decoration
**Font:** Roboto Condensed, self-hosted in `apps/circle/public/fonts/` (`roboto-condensed-400.ttf`, `roboto-condensed-700.ttf`, `roboto-condensed-italic-300.ttf`, `roboto-condensed-italic-700.ttf`, Apache 2.0) via `@font-face` in `presentation/styles/app.css` and `apps/circle/index.html` without Google Fonts; `--font-sans` in `@theme`, fallback stack `"Roboto Condensed", "Helvetica Neue Condensed", system-ui, sans-serif`. Headings/display — 700 italic; body — 400; 700 — accents/buttons; italic 300 is loaded in self-host by owner decision
**Icons:** Phosphor (`@phosphor-icons/react` 2.1.10): Regular 20–22px, active/accent — Fill; Unicode/ASCII placeholders are not used
**Grid and shapes:** screen up to 402px centered, 20px page padding, 4px spacing scale (4/8/12/16/20/24/32/40), 28px section gap, radii 10/14/20/28/full, soft shadows `--app-shadow-sm`/`--app-shadow-md`; card proportion `188/286` (ratio, not fixed dimensions); `viewport-fit=cover` in `apps/circle/index.html`
**Dark scheme:** UIU derivative (UIU has no ready-made dark theme) — UIU neutrals black/gray-28/gray-44/gray-91 + UIU blue; enabled by `data-mode="dark"` (Telegram SDK sets the mode automatically; in the browser it is checked by forcing `document.documentElement.dataset.mode = "dark"`); no browser toggle/`prefers-color-scheme` in the current scope
**Root and styles:** `#app { isolation: isolate; }`; `app.css` order `@source` → `@import "@cloudflare/kumo/styles/tailwind"` → `@import "tailwindcss"` → `@font-face` → `@theme` → unlayered tokens/classes; `body` uses `--font-sans`, background `radial-gradient(120% 55% at 100% 0%, var(--color-kumo-tint) 0%, transparent 58%), var(--color-kumo-canvas)`

### Theme tokens (reference)

Kumo declares semantic tokens both in `@theme` and in `@layer base`; `base` follows `theme`, so application overrides in `@theme` are not used. The reference is stored here and implemented with unlayered selectors `:root, [data-theme="kumo"]` and `[data-mode="dark"]` (after Kumo imports) in `presentation/styles/app.css`; values are verified in the built CSS.

| Kumo token | Light | Dark |
|---|---|---|
| `--color-kumo-canvas` | `#f2f2f2` | `#141414` |
| `--color-kumo-base` | `#ffffff` | `#1f1f1f` |
| `--color-kumo-elevated` | `#f8f8f8` | `#191919` |
| `--color-kumo-recessed` | `#ebebeb` | `#0f0f0f` |
| `--color-kumo-tint` | `#e2f0ff` | `#0e2638` |
| `--color-kumo-overlay` | `#ffffff` | `#242424` |
| `--color-kumo-control` | `#ffffff` | `#1f1f1f` |
| `--color-kumo-interact` | `#e0e0e0` | `#3a3a3a` |
| `--color-kumo-fill` | `#e0e0e0` | `#2a2a2a` |
| `--color-kumo-fill-hover` | `#ebebeb` | `#333333` |
| `--color-kumo-line` | `#e0e0e0` | `#333333` |
| `--color-kumo-hairline` | `#ebebeb` | `#2a2a2a` |
| `--color-kumo-brand` | `#009bff` | `#009bff` |
| `--color-kumo-brand-hover` | `#0040ff` | `#0040ff` |
| `--color-kumo-focus` | `#0040ff` | `#009bff` |
| `--color-kumo-contrast` | `#292929` | `#ffffff` |
| `--color-kumo-success` | `#017746` | `#00ff9b` |
| `--color-kumo-success-tint` | `#daf7e4` | `#0e2a22` |
| `--color-kumo-warning` | `#8d5402` | `#ff9b00` |
| `--color-kumo-warning-tint` | `#ffebd8` | `#2e2110` |
| `--color-kumo-danger` | `#bc0000` | `#ff0000` |
| `--color-kumo-danger-tint` | `#fee9e5` | `#2d1212` |
| `--color-kumo-info` | `#0266ab` | `#009bff` |
| `--color-kumo-info-tint` | `#e2f0ff` | `#0e2638` |
| `--text-color-kumo-default` | `#292929` | `#e0e0e0` |
| `--text-color-kumo-strong` | `#000000` | `#ffffff` |
| `--text-color-kumo-subtle` | `#535353` | `#a4a4a4` |
| `--text-color-kumo-inactive` | `#a4a4a4` | `#7a7a7a` |
| `--text-color-kumo-placeholder` | `#a4a4a4` | `#7a7a7a` |
| `--text-color-kumo-brand` | `#0266ab` | `#5ec0ff` |
| `--text-color-kumo-link` | `#0266ab` | `#5ec0ff` |
| `--text-color-kumo-info` | `#0266ab` | `#009bff` |
| `--text-color-kumo-success` | `#017746` | `#00ff9b` |
| `--text-color-kumo-danger` | `#bc0000` | `#ff0000` |
| `--text-color-kumo-warning` | `#8d5402` | `#ff9b00` |
| `--text-color-kumo-inverse` | `#ffffff` | `#111111` |

Application tokens (in `:root`/`[data-theme="kumo"]` and paired `[data-mode="dark"]`): `--app-brand-soft` (`#e2f0ff` / `#0e2638`), `--app-brand-text` (`#0266ab` / `#5ec0ff`), `--app-ink-faint` (`#a4a4a4` / `#7a7a7a`), `--app-line-strong` (`#a4a4a4` / `#535353`), `--app-shadow-sm`/`--app-shadow-md`, `--app-radius-sm` 10px / `--app-radius-md` 14px / `--app-radius-lg` 20px / `--app-radius-xl` 28px / `--app-radius-full` 999px, scale `--app-space-1..10` (4/8/12/16/20/24/32/40), `--app-screen-max-width` 402px, `--app-page-padding` 20px, `--app-section-gap` 28px, `--app-nav-height` 64px, `--app-nav-offset` 12px, `--app-safe-bottom: env(safe-area-inset-bottom, 0px)`, `--app-content-bottom: calc(var(--app-nav-height) + var(--app-nav-offset) + var(--app-safe-bottom) + 24px)`, `--app-devpanel-bottom: calc(var(--app-nav-height) + var(--app-nav-offset) + var(--app-safe-bottom) + 12px)`, `--app-devpanel-max-width` 260px, `--app-botanical-bg` (dark radial plaque `#4a4a4a → #292929 → #111111`), `--app-hero-halo-bg` (`#535353 → #292929 → #0a0a0a`).

### Actions and navigation semantics

- **Action** (change state, submit, water, plant, save) — `Button`/`ActionButton` only: `primary`/`confirm` — blue (UIU blue), `secondary`/`muted` — light with outline, `ghost` — no background; hover/disabled/loading — Kumo states.
- **Navigation to another screen** — `ArrowLink` (text + `ArrowRight`/`ArrowLeft` icon) or a clickable card (`FlowerCard`, `UserRow`); text arrows `→`/`←` in captions are not used.
- **Prose** — `Link variant="inline"` (`render={<RouterLink ... />}`), e.g. `owner: @username` in `HeroBanner` and detail pages, and `/home` in Profile.
- **`Link variant="plain"` is not used.** Allowed plain-link list: empty (checked across the whole `presentation`).
- Icon button (`PencilSimple`) — `Button variant="secondary" size="sm"` with `aria-label`.

---

## Icons (Phosphor)

| Purpose | Phosphor icon | Weight |
|---|---|---|
| Garden / flower / live flower | `Flower` | Regular; active tab/accent — Fill |
| Leaderboard | `Trophy` | Regular; active tab — Fill |
| Profile | `User` | Regular; active tab — Fill |
| Water / needs watering | `Drop` | Fill in accent actions/status |
| Plant / seed | `Plant` | Regular |
| Edit | `PencilSimple` | Regular |
| Herbarium | `Scroll` | Regular |
| Forward / back navigation | `ArrowRight` / `ArrowLeft` | Regular |
| Show / hide | `Eye` / `EyeSlash` | Regular |
| Share | `ShareNetwork` | Regular |
| Done | `Check` | Regular |
| Notifications / request watering | `Bell` | Regular |

> All icons are SVG components from `@phosphor-icons/react`; size 20–22px (14–15px in badges/links), `aria-hidden` on decorative icons, accessible name for icon buttons via `aria-label`.

---

## Navigation

**Bottom Tab Bar** — floating capsule: `position: fixed`, centered, bottom `calc(var(--app-nav-offset) + var(--app-safe-bottom))`, width `min(366px, calc(100vw - 24px))`, height `var(--app-nav-height)` (64px), `padding: 6px`, radius 22px, background `color-mix(in srgb, var(--color-kumo-base) 88%, transparent)` + `backdrop-filter: blur(18px)`, border `--color-kumo-line`, shadow `--app-shadow-md`; 3 tabs with Phosphor icons and labels (10.5px/500, active 600). Active tab — soft plaque `--app-brand-soft`, text `--app-brand-text`, Fill icon; inactive — `--text-color-kumo-subtle`, hover — `--color-kumo-fill-hover`; `aria-current="page"` is set by `NavLink`.

| # | Tab | Icon | Route |
|---|---|---|---|
| 1 | Сад | `Flower` | `/home` (own) |
| 2 | Рейтинг | `Trophy` | `/leaderboard` |
| 3 | Профиль | `User` | `/profile` |

> Feed (`/feed`) is **not implemented** until backend support exists. The tab is reserved in the backlog.
> Bottom content spacing is controlled by `--app-content-bottom`; pages use the `.app-screen`/`PageContainer` primitive so the bar does not overlap content.

---

## Pages

---

### 1. Home / Garden (`/home` — own, `/garden/[id]` — someone else's)

Main screen. When viewing someone else's garden (`/garden/[id]`), the layout is the same, but edit and plant actions are hidden.

**Screen shell:** `PageContainer` (`.app-screen`); loading is centered `Loader` inside `.app-state`; errors use `.app-state.app-state--error` with Kumo `Text variant="error"`; an invalid user id shows `Неверный пользователь` in the error state.

#### Hero (`HeroBanner`)

- Top row: username (16px/700, `text-kumo-subtle`) and `PencilSimple` icon button — edit profile (own garden only)
- FD balance — **the largest figure** in the header (60px/700 italic, `text-kumo-strong`), with `FD` unit and `FD баланс` caption
- Secondary metrics (12px, `text-kumo-subtle`, dot separator): `120 дней роста`, `3 цветка`, `полито сегодня: 1/3`
- Active flower — large composition: dark round halo plaque (272px), flower image above with `mix-blend-mode: screen` and a slight tilt; if there is no image — `Flower` icon
  - **Hero flower choice:** the flower with the maximum `day` (= longest growing). Flower total FD = `day*(day+1)/2` — grows monotonically with `day`, no need to store separately. The client sorts the `GET /api/flowers/user/:id` result by `day DESC` and takes the first one.
  - Below the image: FD sum (19px/700), `день роста: N` line and status: `нуждается в поливе` with `Drop` icon (fill, warning) or `полит сегодня`
- Buttons: `ActionButton variant="confirm"` + `Drop` — **Полить** (when not watered today); `ActionButton variant="secondary"` + `Plant` — **Посадить цветок** (own garden only); button icons are Phosphor; operation status is small text
- Someone else's garden (`/garden/[id]`): no edit button; line `owner: @username` with `Link variant="inline"` to `/garden/[id]`; plant button hidden
- Hero is not forced to full-screen height (`min-height` does not set 100dvh); bottom content spacing — token `--app-content-bottom`

#### Seeds preview (Home only)

- Section: `PageSection` + `SectionHeader` (`app-section-head`/`app-section-title`), title `семена` (22px/700 italic, `text-kumo-strong`), action `ArrowLink` **Смотреть все** → `/seeds`
- 3 cards (`FlowerCard`, `type="seed"`) in a 3-column grid (`app-page-padding grid grid-cols-3 gap-2`); card proportion `188/286`; title is template display name or `Семя #id`
- Empty state: `Семян пока нет — живой цветок даёт семя каждые 7 дней.`

#### Herbarium preview

- Section: `PageSection` + `SectionHeader`, title `гербарий`, action `ArrowLink` **Смотреть все** → `/herbarium` on Home or **Мой сад** → `/home` on Garden
- 3 cards (`FlowerCard`, `type="herbarium"`) in a 3-column grid (`app-page-padding grid grid-cols-3 gap-2`), proportion `188/286`
- Empty states: `Гербарий пуст.` on Home; `Публичный гербарий пуст.` on Garden
- Garden has no seeds preview and no plant/edit actions (behavior preserved; no extra sections)

---

### 2. Seeds — All seeds (`/seeds`)

Inventory of the current user's seeds.

**Layout:** `PageContainer`; page heading `.app-page-head` with `.app-page-title` `семена` (h1)

**Grid:** 2-column seed grid (`app-page-padding grid grid-cols-2 gap-3`, `FlowerCard`, `type="seed"`), proportion `188/286`; card title `Display name · N шт.` or `Семя #id · N шт.`

**Empty state:** `У вас пока нет семян. Каждые 7 дней живой цветок даёт новое семя — поливайте цветы, чтобы получать семена.`

**Request seeds form:**
- Kumo `LayerCard` with `.app-form-card` (token-based margin/padding/border/radius/shadow) and `.app-form-stack` with heading `Запросить семена`
- `Input` `target_username`, label `У кого просить (username)`, placeholder `username`, `autocomplete="off"`, `spellCheck={false}`, required
- `Select` `Цветок` with template options (display names)
- Status line (Kumo `Text variant="secondary" size="sm"`) and `ActionButton variant="primary"` submit `Запросить семена`
- Loading uses `.app-state`; errors use `.app-state.app-state--error`

---

### 3. Seed Detail (`/seeds/[id]`)

**Screen shell:** `PageContainer`; back is `ArrowLink direction="left"` **Все семена** → `/seeds` in `.app-page-head`

**Layout:**
- Detail media `.app-detail-media`: botanical plaque, centered, max-width 336px, aspect-ratio `336/446`; round badge `.app-detail-badge` with `Plant` icon top-left; image with display name as `alt`
- Page title `.app-page-title` (h1) — template display name
- Flavour text (Kumo `Text variant="secondary"`): seed of a seasonal flower, new seed every 7 days, plant or share
- Meta list `.app-meta-list`: `Количество: N шт.`, `Сезон: <season>`
- Status line (Kumo `Text variant="secondary" size="sm"`)
- `ActionButton variant="confirm"` **Посадить цветок** — plants the seed as a new flower (disabled when `quantity < 1`), success navigates to `/flower/:id`; error/status text shown on the page
- Share card: Kumo `LayerCard` with `.app-form-card` / `.app-form-stack`, heading `Поделиться`:
  - `Input` `share_username`, label `Кому (username)`, placeholder `username`, `autocomplete="off"`, `spellCheck={false}`, required
  - `Input` `share_quantity`, label `Количество`, `type="number"`, `inputMode="numeric"`, required
  - `ActionButton variant="primary"` submit `Поделиться`; status `Семена переданы` on success
- Not found state: `Семя не найдено.` and `ArrowLink direction="left"` **Все семена** → `/seeds`
- Loading uses `.app-state`; errors use `.app-state.app-state--error`

---

### 4. Flower Detail — Live flower (`/flower/[id]`)

Detail page of an active (live) flower.

**Header:** `.app-page-head` with `owner: @username` — `Link variant="inline"` to `/garden/[id]`

**Layout:**
- Detail media `.app-detail-media`: botanical plaque (aspect-ratio `336/446`); badge `.app-detail-badge` with `Flower` icon top-left; image with display name as `alt`; FD plaque `.app-detail-fd` bottom-left showing `{total_fd} FD`
- Meta list `.app-meta-list`: `Посажен: DD.MM.YYYY`, `Принес за все время: NNN FD`, `День роста: N`
- For a dried flower: `Умер: DD.MM.YYYY ·` with `ArrowLink` **в гербарий** → `/herbarium/[id]`; action buttons are hidden
- Status line (Kumo `Text variant="secondary" size="sm"`)
- Buttons (available to **all users**, including the owner, for a live flower):
  - **Полить** — `ActionButton variant="confirm"` + `Drop` — water the flower (once a day per user)
  - **Запросить полив** — `ActionButton variant="primary"` + `Bell` — notify others that watering is needed
- Loading uses `.app-state`; errors use `.app-state.app-state--error`

> Watering is available to everyone — both the owner and guests. "Запросить полив" sends a notification/request (notification mechanics already exist in the API).

---

### 5. Herbarium — Herbarium (`/herbarium`)

Collection of the user's dead flowers.

**Layout:**

- Page heading `.app-page-head` with `.app-page-title` `гербарий` (h1)
- Featured flower (first public flower, otherwise first hidden flower): `.app-detail-media` botanical plaque with `.app-detail-badge` `Scroll` top-left; image wrapped in a `.app-detail-media-link` `RouterLink` to `/herbarium/[id]`; display name as `alt`
- Overall empty state: `Ваш гербарий пуст — здесь будут жить воспоминания о цветках`

#### Витрина (public)
- Divider label `.app-divider-label` `Витрина`
- 2-column card grid (`app-page-padding grid grid-cols-2 gap-3`, `FlowerCard`, `type="herbarium"`), proportion `188/286`, title = display name; public flowers only
- Empty state: `Публичная витрина пуста.`

#### Скрытые
- Divider label `.app-divider-label` `Скрытые`
- Same cards for flowers hidden from the showcase; title `Display name (скрыт)` or `скрыт` when the template is missing
- **Visible to the owner only.** Hidden flowers are not shown when viewing someone else's garden (`/garden/[id]` → herbarium preview)
- Empty state: `Скрытых цветков нет.`

Loading uses `.app-state`; errors use `.app-state.app-state--error`.

---

### 6. Herbarium Flower — Dead flower (`/herbarium/[id]`)

**Header:** `.app-page-head` with `owner: @username` — `Link variant="inline"` to `/garden/[id]`

**Layout:**
- Error state: `.app-page-head` with error `Text` (`Не найдено` or API error) and back `ArrowLink direction="left"` **Гербарий** → `/herbarium`
- Detail media `.app-detail-media`: botanical plaque with `.app-detail-badge` `Scroll` top-left; image with display name as `alt`
- Meta list `.app-meta-list`: `Принес за все время: NNN FD`, `Посажен: DD.MM.YYYY`, `Умер: DD.MM.YYYY`, `Статус: скрыт из витрины` or `выставлен в витрине`
- Status line (Kumo `Text variant="secondary" size="sm"`)
- Toggle button (only when the current user is the owner and the flower is dried):
  - When hidden: **Выставить** — `ActionButton variant="primary"` + `Eye` — add to the public showcase
  - When shown: **Скрыть** — `ActionButton variant="muted"` + `EyeSlash` — remove from the showcase
- Loading uses `.app-state`

---

### 7. Leaderboard (`/leaderboard`)

**Screen shell:** `PageContainer` with class `app-screen--with-sticky` (adds bottom spacing to compensate the sticky current-user row)

**Tabs:** `FD` | `Дней подряд` | `Семена` (Kumo `Tabs variant="underline"` inside `app-page-padding pt-2`)

> Tab "Поливы" (Верда) — **backlog**, not implemented now.

**Layout per tab:**
- Page heading `.app-page-head` with `.app-page-title` `Рейтинг` (h1)
- List of `UserRow` lines: `[rank] [username] [score]` (no avatar image; grid `44px 1fr auto`)
- Current user row is **highlighted** (`app-user-row--highlight`, `--color-kumo-success-tint`) and also shown in a sticky row `.app-sticky-row` fixed above BottomNav: `position: fixed`, centered, `width: 100%`, `max-width: var(--app-screen-max-width)`, `bottom: calc(var(--app-nav-height) + var(--app-nav-offset) + var(--app-safe-bottom))`, `z-index: 20`, top border `--color-kumo-line`; styled via tokens, no hard-coded offsets
- Tabs units: `FD`, `дн.`, `шт.`
- Empty state: `Пока никого нет в рейтинге.`
- Loading uses `.app-state`; errors use `.app-state.app-state--error`
- CSR SPA (SSR out of scope)

---

### 8. Profile (`/profile`)

- Page heading `.app-page-head` with `.app-page-title` `Профиль` (h1)
- Meta list `.app-meta-list`: `Логин: <username>`, `FD баланс: <n>`, `Цветков: <n>`
- Navigation to notifications — `ArrowLink` **Уведомления** → `/notifications`
- Form in `.app-form-stack app-page-padding`:
  - Kumo `Input` `first_name`, label `Имя`, `autoComplete="name"`, placeholder `first_name`, required
  - Status line (Kumo `Text variant="secondary" size="sm"`)
  - `ActionButton variant="primary"` + `PencilSimple` — **Сохранить имя**
  - `ActionButton variant="muted"` — **Выйти** (logs out and navigates to `/auth`)
- Footer: `Version: <appVersion>` (Kumo `Text variant="secondary" size="sm"`) and `Ссылка на свой сад:` with `Link variant="inline"` `/home`
- Loading uses `.app-state`; errors use `.app-state.app-state--error`

---

### 9. Auth (`/auth`)

- Outside `AppLayout`: no BottomNav and no DevPanel; `PageContainer` with class `app-screen--bare` (padding-bottom `var(--app-space-6)` only)
- Page heading `.app-page-head` with `.app-page-title` (h1) `Garden of the Goddess of Flowers`
- Form in `.app-form-stack app-page-padding`:
  - `Input` `username`, label `Логин`, `autoComplete="username"`, `spellCheck={false}`, placeholder `username`, required
  - `Input` `password`, label `Пароль`, `type="password"`, `autoComplete="current-password"` in login mode or `"new-password"` in register mode, placeholder `password`, required
  - Register mode adds `Input` `first_name`, label `Имя`, `autoComplete="name"`, placeholder `first_name`
  - Error `Text variant="error" size="sm"`
  - `ActionButton variant="confirm"` submit — `Войти` / `Зарегистрироваться`
  - Ghost `Button` (`variant="ghost" size="sm"`) toggles the mode — `Нет аккаунта? Регистрация` / `Уже есть аккаунт? Вход`
- Authenticated users are redirected to `/home`; successful login/registration navigates to `/home`; CSR SPA (SSR out of scope)

---

### 10. Notifications (`/notifications`)

- Page heading `.app-page-head`: back `ArrowLink direction="left"` **Сад** → `/home` and `.app-page-title` `Уведомления` (h1)
- Event feed: rows `.app-list-row`, unread rows also get `.app-list-row--unread`; row text from `notificationText`, date in `.app-list-row-date` (`--text-color-kumo-subtle`)
  - Read row: `--color-kumo-base`, normal weight
  - Unread row: `--color-kumo-elevated`, weight 600
- Button **Отметить все прочитанными** — `ActionButton variant="primary"` when the list is not empty
- Empty state: `Уведомлений пока нет.`
- Loading uses `.app-state`; errors use `.app-state.app-state--error`; CSR, behind authentication

---

## Components

---

### Shared Kumo components in presentation

- Kumo `Input` — forms (`/auth`, `/profile`, `/seeds/:id`, `/seeds`, DevPanel)
- Kumo `Tabs` (`variant="underline"`) — leaderboard tabs
- Kumo `Select` — flower choice in "Запросить семена"
- Kumo `LayerCard` — FlowerCard cards and form cards (`.app-form-card`)
- Kumo `Empty` — empty states; Kumo `Loader` — loading; Kumo `Text` — headings in forms, statuses, errors, secondary text
- Kumo `Button` — foundation for `ActionButton`, icon buttons and ghost toggle buttons; `Link` (`inline`/`current`) for prose (`variant="plain"` is not used)
- All imports are granular (`@cloudflare/kumo/components/*`); colors/fonts/radii/shadows go through tokens from "Theme tokens"
- Own primitive classes (`app-*`) are unlayered in `app.css`, without `!important` and flat hex values in components

### Layout primitives

`presentation/layouts/page-layout.component.tsx` and classes in `app.css`: `PageContainer`/`.app-screen` (container up to 402px, centered, `min-height: 100dvh`, bottom padding from `--app-content-bottom`), `.app-screen--with-sticky` (extra bottom padding compensating the sticky row height on Leaderboard), `.app-screen--bare` (auth container without BottomNav reserve, declared after `.app-screen`), `PageSection`/`.app-section` (28px section gap), `SectionHeader`/`.app-section-head` + `.app-section-title` (22px/700 italic heading and `ArrowLink` action slot), `.app-page-padding` (20px inline padding), tokens `--app-nav-height`, `--app-nav-offset`, `--app-safe-bottom`, `--app-content-bottom`, `--app-devpanel-bottom`.

### Page pattern classes

Unlayered token-based classes in `app.css` used by the pages:

- `.app-page-head` — page header block (`padding: var(--app-space-4) var(--app-page-padding)`, vertical gap `--app-space-2`, left-aligned); `.app-page-title` — page h1 (22px/700 italic like `.app-section-title`)
- `.app-state` — centered loading/empty state within the screen (`padding: var(--app-space-4) var(--app-page-padding)`, flex column centered); `.app-state--error` — top-left error variant (`flex: none`, align/justify start)
- `.app-detail-media` — detail botanical plaque: centered, `width: 100%`, `max-width: 336px`, `aspect-ratio: 336 / 446`, background `--app-botanical-bg`, radius `--app-radius-lg`, `overflow: hidden`, `position: relative`; images `max-width: 88%`, `max-height: 86%`, `object-fit: contain`, `mix-blend-mode: screen`; `.app-detail-media-link` centers a clickable `RouterLink` wrapper
- `.app-detail-badge` — round 28px badge like `.app-flower-card-badge` (base background, hairline border, `--app-brand-text`, 15px icon) top-left
- `.app-detail-fd` — FD plaque bottom-left: `color-mix(base 90%, transparent)`, radius `--app-radius-md`, shadow `--app-shadow-sm`, 15px/700
- `.app-meta-list` — vertical meta list (column, gap `--app-space-2`, 16px/22px base text)
- `.app-divider-label` — labelled divider (`Витрина`/`Скрытые`): 16px/600 with line `--color-kumo-line`, gap `--app-space-2`, inline padding `--app-page-padding`
- `.app-form-card` — Kumo `LayerCard` form card: margin `--app-space-3 var(--app-page-padding)`, padding `--app-space-4`, base background, `--color-kumo-line` border, radius `--app-radius-lg`, shadow `--app-shadow-sm`; `.app-form-stack` — vertical form/status stack with gap `--app-space-3`
- `.app-list-row` / `.app-list-row--unread` — notification rows: padding `--app-space-3 var(--app-page-padding)`, bottom border `--color-kumo-hairline`; read row `--color-kumo-base`/normal, unread row `--color-kumo-elevated`/600; `.app-list-row-date` — subtle date line
- `.app-sticky-row` — fixed sticky current-user row on Leaderboard: centered, `width: 100%`, `max-width: var(--app-screen-max-width)`, `bottom: calc(var(--app-nav-height) + var(--app-nav-offset) + var(--app-safe-bottom))`, `z-index: 20`, top border `--color-kumo-line`; the current row's tint comes from `UserRow` highlight

### ArrowLink

Navigation between screens: `RouterLink` with text and a Phosphor icon (`ArrowRight` by default after the text, `direction="left"` — `ArrowLeft` before the text). Appearance: inline-flex pill `border-radius: var(--app-radius-full)`, background `--app-brand-soft`, text `--app-brand-text` 12px/600, icon 14px; hover — `--color-kumo-tint`. Not used for actions (use `Button`/`ActionButton`).

---

### FlowerCard

Used in garden preview, seeds grid, herbarium grid

```
┌───────────────────┐
│ (type-icon)       │  ← round badge icon: Flower / Plant / Scroll — top-left
│                   │
│    [image]        │  ← dark botanical plaque, image with mix-blend-mode: screen
│                   │
│ 10 FD    [Drop]   │  ← FD bottom-left, status bottom-right
│ title             │  ← optional, ellipsis truncation
└───────────────────┘
```

**Variants (type):**

| type | Icon | Status bottom-right |
|------|------------|---------------------|
| `flower` | `Flower` | `Drop` (fill, warning) when watering is needed |
| `seed` | `Plant` | none |
| `herbarium` | `Scroll` | none |

**Foundation:** Kumo `LayerCard` + round icon badge; proportion `aspect-ratio: 188 / 286` (width/height, not fixed px), background `--color-kumo-base`, border `--color-kumo-line`, radius `--app-radius-lg`, shadow `--app-shadow-sm`; media plaque `--app-botanical-bg`, image `max-width: 88%`, `max-height: 86%`, `object-fit: contain`, `mix-blend-mode: screen`; title `text-kumo-subtle`; `highlighted` — brand ring (2px inset `--color-kumo-brand`), as in the approved prototype; placeholder without image — `Flower` icon on the plaque; clickable card (`RouterLink` when `to` is passed).

---

### ActionButton

Wrapper around Kumo `Button` (`size="lg"`, `w-full`, `loading`/`disabled` are Kumo props, `type`, `onClick`):

| variant | Kumo appearance | Usage |
|---------|-----------------|-------|
| `primary` | primary (UIU blue `#009bff`, hover `#0040ff`) | Save name, Request seeds, Share, Request watering, Show, Mark all read |
| `confirm` | primary (UIU blue; semantic alias for watering/planting) | Water, Plant a flower, Auth submit |
| `secondary` | secondary (light with outline) | Plant a flower in HeroBanner, secondary actions |
| `muted` | secondary | Hide, Log out, inactive actions |

Width `100%`, height 48px, radius `--app-radius-md` (14px), padding 0 18px, typography 15px/600, icon in children 18px (`gap: 8px`); primary/confirm — solid UIU blue with UIU blue-dark hover (no Kumo gradient default), secondary — light background, `--app-line-strong` outline, hover `--color-kumo-fill-hover`. Button classes `.app-action-button*` are token-based, without `!important`.

---

### BottomNav

- Floating capsule centered at the bottom (`fixed`, `left: 50%`, `transform: translateX(-50%)`), `bottom: calc(var(--app-nav-offset) + var(--app-safe-bottom))`, width `min(366px, calc(100vw - 24px))`, height `var(--app-nav-height)` (64px), `z-30`, radius 22px, `padding: 6px`, background `color-mix(base 88%, transparent)` + `backdrop-filter: blur(18px)`, border `--color-kumo-line`, shadow `--app-shadow-md`
- 3 tabs: Сад / Рейтинг / Профиль (`NavLink`, `aria-current="page"` from `NavLink`), Phosphor icons `Flower`/`Trophy`/`User` (Regular; active — Fill) + label
- Active tab — `--app-brand-soft`, `font-semibold`, `--app-brand-text`; inactive — `text-kumo-subtle`, hover — `--color-kumo-fill-hover`

---

### HeroBanner

- Section without forced 100dvh height; padding 18px 20px 0, vertical composition
- Header: username (16px/700, `text-kumo-subtle`) + `PencilSimple` icon button (`aria-label="Редактировать профиль"`, own garden only); FD balance (60px/700 italic `text-kumo-strong`) + `FD` + `FD баланс`; 12px metrics separated by dot
- For someone else's garden: `owner: @username` via `Link variant="inline"` with `RouterLink`
- Flower: round dark halo plaque 272px (`--app-hero-halo-bg`) + 236px image with `mix-blend-mode: screen`, `rotate(-7deg)`; without image — `Flower` icon; below it FD (19px/700) and `день роста: N` + watering status with `Drop` icon (fill, warning)
- Operation status — small text (`text-kumo-subtle`)
- CTA: `ActionButton variant="confirm"` + `Drop` — "Полить" (when watering is needed); `ActionButton variant="secondary"` + `Plant` — "Посадить цветок" (own garden only); buttons in a column `gap: 10px`

---

### UserRow (Leaderboard)

```
[rank]  [username]   [score]
```

Row is a link to `/garden/:id` (grid `44px 1fr auto`, `gap: 10px`, `padding: 12px var(--app-page-padding)`, `border-bottom: 1px solid var(--color-kumo-hairline)`), hover `bg-kumo-tint`; current user — `bg-kumo-success-tint`; rank/score — 18px/700 `text-kumo-strong`; `first_name` — small `text-kumo-subtle`; leaderboard sticky row is positioned above BottomNav via tokens (`.app-sticky-row`), without hard-coded offsets.

---

### DevPanel

- Only with `config.isDev`; `fixed` left `left: 8px`, `bottom: var(--app-devpanel-bottom)` (above the BottomNav capsule), `z-40`, `max-width: var(--app-devpanel-max-width)` (260px), radius `--app-radius-sm`, border `--color-kumo-line`, background `--color-kumo-base`, shadow `--app-shadow-md`, small 12px text
- All `/api/dev/*` actions are preserved: user selection/`Сменить`, `+24h tick`, `Reset`, seed granting (`flower_id`, `qty`, `Seeds`), status; collapsed/expanded via `<details>`/`<summary>`

---

## Dark scheme

- Dark token values are applied by the `[data-mode="dark"]` selector (as in Kumo); `color-scheme: dark`
- Telegram adapter sets `document.documentElement.dataset.mode = "dark"` from `themeParams.isDark`; browser verification is done by forcing the attribute after page load (the adapter may reset it when `backgroundColor` is empty — this is a verification technique, not a theme switch)
- Floral PNGs with an opaque black background are shown on the dark botanical plaque with `mix-blend-mode: screen`; server assets are not changed
