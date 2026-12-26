# UI Specification — Garden of the Goddess of Flowers

> Логика игры: `docs/game-logic.md` | Роуты и архитектура: `docs/planning.md`

---

## Design System

**Стиль:** дизайн-система Kumo (`@cloudflare/kumo` 2.22.0) + утверждённое направление «Ботанический сад» на палитре и типографике UIU (`iwwwanow_uiu`); компоненты Kumo остаются основой, семантические токены переопределены в презентации
**Палитра:** синий акцент UIU `#009bff` (hover `#0040ff`), светло-серые поверхности и нейтрали UIU; зелёный/оранжевый/красный — только статусы (успех/предупреждение/опасность), не для декора
**Шрифт:** Roboto Condensed, self-host в `apps/circle/public/fonts/` (`roboto-condensed-400.ttf`, `roboto-condensed-700.ttf`, `roboto-condensed-italic-300.ttf`, `roboto-condensed-italic-700.ttf`, Apache 2.0) через `@font-face` в `presentation/styles/app.css` и `apps/circle/index.html` без Google Fonts; `--font-sans` в `@theme`, fallback-стек `"Roboto Condensed", "Helvetica Neue Condensed", system-ui, sans-serif`. Заголовки/дисплей — 700 italic; основной текст — 400; 700 — акценты/кнопки; italic 300 подключён в self-host по решению владельца
**Иконки:** Phosphor (`@phosphor-icons/react` 2.1.10): Regular 20–22px, активные/акцентные — Fill; Unicode/ASCII-плейсхолдеры не используются
**Сетка и формы:** экран до 402px по центру, поля 20px, шаг отступов 4px (4/8/12/16/20/24/32/40), секции 28px, радиусы 10/14/20/28/full, мягкие тени `--app-shadow-sm`/`--app-shadow-md`; пропорция карточек `188/286` (отношение, не фиксированные размеры); `viewport-fit=cover` в `apps/circle/index.html`
**Тёмная схема:** производная UIU (готовой тёмной темы в UIU нет) — нейтрали UIU black/gray-28/gray-44/gray-91 + UIU blue; включается `data-mode="dark"` (Telegram SDK выставляет режим автоматически, в браузере проверяется принудительным `document.documentElement.dataset.mode = "dark"`); браузерного переключателя/`prefers-color-scheme` в текущем объёме нет
**Корень и стили:** `#app { isolation: isolate; }`; в `app.css` порядок `@source` → `@import "@cloudflare/kumo/styles/tailwind"` → `@import "tailwindcss"` → `@font-face` → `@theme` → unlayered-токены/классы; `body` использует `--font-sans`, фон `radial-gradient(120% 55% at 100% 0%, var(--color-kumo-tint) 0%, transparent 58%), var(--color-kumo-canvas)`

### Токены темы (эталон)

Kumo объявляет семантические токены и в `@theme`, и в `@layer base`; `base` идёт после `theme`, поэтому переопределения в приложенческом `@theme` не используются. Эталон хранится здесь и реализуется unlayered-селекторами `:root, [data-theme="kumo"]` и `[data-mode="dark"]` (после импортов Kumo) в `presentation/styles/app.css`; значения проверяются в собранном CSS.

| Токен Kumo | Light | Dark |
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

Прикладные токены (в `:root`/`[data-theme="kumo"]` и парном `[data-mode="dark"]`): `--app-brand-soft` (`#e2f0ff` / `#0e2638`), `--app-brand-text` (`#0266ab` / `#5ec0ff`), `--app-ink-faint` (`#a4a4a4` / `#7a7a7a`), `--app-line-strong` (`#a4a4a4` / `#535353`), `--app-shadow-sm`/`--app-shadow-md`, `--app-radius-sm` 10px / `--app-radius-md` 14px / `--app-radius-lg` 20px / `--app-radius-xl` 28px / `--app-radius-full` 999px, шкала `--app-space-1..10` (4/8/12/16/20/24/32/40), `--app-screen-max-width` 402px, `--app-page-padding` 20px, `--app-section-gap` 28px, `--app-nav-height` 64px, `--app-nav-offset` 12px, `--app-safe-bottom: env(safe-area-inset-bottom, 0px)`, `--app-content-bottom: calc(var(--app-nav-height) + var(--app-nav-offset) + var(--app-safe-bottom) + 24px)`, `--app-devpanel-bottom: calc(var(--app-nav-height) + var(--app-nav-offset) + var(--app-safe-bottom) + 12px)`, `--app-devpanel-max-width` 260px, `--app-botanical-bg` (тёмная радиальная плашка `#4a4a4a → #292929 → #111111`), `--app-hero-halo-bg` (`#535353 → #292929 → #0a0a0a`).

### Семантика действий и переходов

- **Действие** (изменить состояние, отправить, полить, посадить, сохранить) — только `Button`/`ActionButton`: `primary`/`confirm` — синяя (UIU blue), `secondary`/`muted` — светлая с обводкой, `ghost` — без фона; hover/disabled/loading — состояния Kumo.
- **Переход на другой экран** — `ArrowLink` (текст + иконка `ArrowRight`/`ArrowLeft`) или кликабельная карточка (`FlowerCard`, `UserRow`); текстовые стрелки `→`/`←` в подписях не используются.
- **Внутри прозы** — `Link variant="inline"` (`render={<RouterLink ... />}`), например `owner: @username` в `HeroBanner`.
- **`Link variant="plain"` не используется.** Перечень разрешённых plain-ссылок: пусто (проверяется по общим компонентам, layouts и styles; страницы переводятся в пункте 2 мастер-плана).
- Иконка-кнопка (`PencilSimple`) — `Button variant="secondary" size="sm"` с `aria-label`.

---

## Иконки (Phosphor)

| Назначение | Иконка Phosphor | Начертание |
|---|---|---|
| Сад / цветок / живой цветок | `Flower` | Regular; активный таб/акцент — Fill |
| Рейтинг | `Trophy` | Regular; активный таб — Fill |
| Профиль | `User` | Regular; активный таб — Fill |
| Полить / нуждается в поливе | `Drop` | Fill в акцентных действиях/статусе |
| Посадить / семя | `Plant` | Regular |
| Редактировать | `PencilSimple` | Regular |
| Гербарий | `Scroll` | Regular |
| Переход вперёд / назад | `ArrowRight` / `ArrowLeft` | Regular |
| Выставить / скрыть | `Eye` / `EyeSlash` | Regular |
| Поделиться | `ShareNetwork` | Regular |
| Готово | `Check` | Regular |
| Уведомления / запросить полив | `Bell` | Regular |

> Все иконки — SVG-компоненты `@phosphor-icons/react`; размер 20–22px (в бейджах/ссылках — 14–15px), `aria-hidden` у декоративных, подпись у иконочных кнопок через `aria-label`.

---

## Навигация

**Bottom Tab Bar** — плавающая капсула: `position: fixed`, по центру, низ `calc(var(--app-nav-offset) + var(--app-safe-bottom))`, ширина `min(366px, calc(100vw - 24px))`, высота `var(--app-nav-height)` (64px), `padding: 6px`, радиус 22px, фон `color-mix(in srgb, var(--color-kumo-base) 88%, transparent)` + `backdrop-filter: blur(18px)`, граница `--color-kumo-line`, тень `--app-shadow-md`; 3 таба с иконками Phosphor и подписями (10.5px/500, активный 600). Активный таб — мягкая плашка `--app-brand-soft`, текст `--app-brand-text`, иконка Fill; неактивный — `--text-color-kumo-subtle`, hover — `--color-kumo-fill-hover`; `aria-current="page"` проставляет `NavLink`.

| # | Таб | Иконка | Роут |
|---|---|---|---|
| 1 | Сад | `Flower` | `/home` (свой) |
| 2 | Рейтинг | `Trophy` | `/leaderboard` |
| 3 | Профиль | `User` | `/profile` |

> Лента (`/feed`) — **не реализуется** до появления backend-поддержки. Таб зарезервирован в бэклоге.
> Отступы контента снизу задаются токеном `--app-content-bottom`; страницы используют примитив `.app-screen`/`PageContainer`, бар не перекрывает контент.

---

## Страницы

---

### 1. Home / Сад (`/home` — свой, `/garden/[id]` — чужой)

Главный экран. При просмотре чужого сада (`/garden/[id]`) — те же блоки, кнопки редактирования скрыты.

#### Hero (`HeroBanner`)

- Верхняя строка: имя пользователя (16px/700, `text-kumo-subtle`) и иконка-кнопка `PencilSimple` — редактировать профиль (только свой сад)
- Баланс FD — **самая крупная цифра** в хэдере (60px/700 italic, `text-kumo-strong`), рядом единица `FD`, подпись `FD баланс`
- Вторичные метрики (12px, `text-kumo-subtle`, через разделитель-точку): `120 дней роста`, `3 цветка`, `полито сегодня: 1/3`
- Активный цветок — большая композиция: тёмная круглая плашка-халo (272px), изображение цветка поверх с `mix-blend-mode: screen` и лёгким наклоном; если изображения нет — иконка `Flower`
  - **Выбор цветка для hero:** показывается цветок с максимальным `day` (= самый долгорастущий). Total FD цветка = `day*(day+1)/2` — монотонно растёт с `day`, хранить отдельно не нужно. Клиент сортирует результат `GET /api/flowers/user/:id` по `day DESC`, берёт первый.
  - Под изображением: сумма FD (19px/700), строка `день роста: N` и статус: `нуждается в поливе` с иконкой `Drop` (fill, цвет warning) или `полит сегодня`
- Кнопки: `ActionButton variant="confirm"` + иконка `Drop` — **Полить** (если сегодня ещё не поливал); `ActionButton variant="secondary"` + иконка `Plant` — **Посадить цветок** (только свой сад); иконки в кнопках — Phosphor; статус операции — мелким текстом
- При просмотре чужого сада (`/garden/[id]`): вместо кнопки редактирования — строка `owner: @username` с `Link variant="inline"` на `/garden/[id]`; кнопка «Посадить» скрыта
- Hero не растянут на весь экран принудительно (`min-height` не задаёт 100dvh); нижний отступ контента — токен `--app-content-bottom`

#### Seeds preview

- Заголовок секции: `семена` (22px/700 italic, `text-kumo-strong`)
- 3 карточки (`FlowerCard`, `type="seed"`) в 3-column сетке; пропорция карточек `188/286`
- Переход **Смотреть все** — `ArrowLink` с иконкой `ArrowRight` → `/seeds`

#### Herbarium preview

- Заголовок секции: `гербарий`
- 3 карточки (`FlowerCard`, `type="herbarium"`), пропорция `188/286`
- Переход **Смотреть все** — `ArrowLink` → `/herbarium`

---

### 2. Seeds — Все семена (`/seeds`)

Полный инвентарь семян текущего пользователя.

**Layout:** 2-column card grid (`FlowerCard`, `type="seed"`), скролл, пропорция `188/286`  
**Empty state:** "У вас пока нет семян" + текст о том, как получить (каждые 7 дней с живого цветка)

---

### 3. Seed Detail — Семя (`/seeds/[id]`)

**Layout:**
- Назад — `ArrowLink` с `ArrowLeft` **Все семена** → `/seeds`
- Большое изображение (aspect-ratio 336/446) на ботанической плашке; иконка типа `Plant` в круглом бейдже сверху-слева
- Кнопки:
  - **Посадить цветок** — `ActionButton variant="confirm"` — засевает семя как новый цветок
  - **Поделиться** — `ActionButton variant="primary"` — передать семя другому пользователю
- Блок описания (серый фон) — флейвор-текст / лор
- Мета: `Приобретено: DD.MM.YYYY`, `От: @username`

---

### 4. Flower Detail — Живой цветок (`/flower/[id]`)

Детальная страница активного (живого) цветка.

**Аннотация:** `owner: @username` — `Link variant="inline"` на `/garden/[id]`

**Layout:**
- Большое изображение (aspect-ratio 336/446)
- Бейдж типа цветка — иконка `Flower` сверху-слева
- `10 FD` — внизу изображения (сколько заработано цветком за всё время)
- Кнопки (доступны **всем пользователям**, включая владельца):
  - **Полить** — `ActionButton variant="confirm"` + `Drop` — полить цветок (раз в день на пользователя)
  - **Запросить полив** — `ActionButton variant="primary"` — уведомить других о необходимости полива
- Стата: `Посажен: DD.MM.YYYY`, `Принес за все время: XXXX FD`, `День роста: N`; у засохшего — ссылка `ArrowLink` «в гербарий» с `ArrowRight` на `/herbarium/[id]`

> Полив доступен всем — и владельцу, и гостям. "Запросить полив" отправляет уведомление/запрос (механика нотификаций уже в API).

---

### 5. Herbarium — Гербарий (`/herbarium`)

Коллекция мёртвых цветков пользователя.

**Layout:**

#### Витрина (публичная)
- Крупное изображение последнего/избранного цветка вверху; бейдж `Scroll` сверху-слева
- 2-column card grid (`FlowerCard`, `type="herbarium"`), пропорция `188/286` — только публичные

#### Скрытые
- Разделитель с лейблом `Скрытые`
- Те же карточки — цветки, которые пользователь скрыл из витрины
- **Видны только владельцу.** При просмотре чужого гербария (`/garden/[id]` → herbarium preview) скрытые не показываются.

**Empty state:** "Ваш гербарий пуст — здесь будут жить воспоминания о цветках"

---

### 6. Herbarium Flower — Мёртвый цветок (`/herbarium/[id]`)

**Layout:**
- Назад — `ArrowLink` с `ArrowLeft` **Гербарий** → `/herbarium` (в состоянии ошибки)
- Большое изображение (aspect-ratio 336/446); бейдж `Scroll` сверху-слева
- Кнопка (toggle):
  - Если скрыт: **Выставить** — `ActionButton variant="primary"` + `Eye` — добавить в публичную витрину
  - Если выставлен: **Скрыть** — `ActionButton variant="muted"` + `EyeSlash` — убрать из витрины
- Стата:
  - `Принес за все время: XXXX FD`
  - `Посажен: DD.MM.YYYY`
  - `Умер: DD.MM.YYYY`

---

### 7. Leaderboard — Рейтинг (`/leaderboard`)

**Табы:** `FD` | `Дней подряд` | `Семена`

> Таб "Поливы" (Верда) — **в бэклоге**, не реализуется сейчас.

**Layout per tab:**
- Список строк `UserRow`: `[rank] [avatar] [username]   [score]`
- Строка текущего пользователя **выделена** (sticky снизу над BottomNav, `bg-kumo-success-tint`)
- CSR SPA (SSR вне области)

---

### 8. Profile (`/profile`)

- Username, FD-баланс, число цветков
- Кнопка редактировать имя — `ActionButton variant="primary"` + иконка `PencilSimple`
- Переход к уведомлениям — `ArrowLink` **Уведомления** с `ArrowRight` → `/notifications`
- Кнопка выхода — `ActionButton variant="muted"`
- Ссылка на свой сад — `Link variant="inline"` `/home`

---

### 9. Auth (`/auth`)

- Форма: логин / регистрация (переключение), Kumo `Input` + `Button`; `autocomplete`/`name` для браузерного автозаполнения
- CSR SPA (SSR вне области)

---

### 10. Notifications (`/notifications`)

- Назад — `ArrowLink` с `ArrowLeft` **Сад** → `/home`
- Лента событий: кто полил, умер цветок, получено семя
- Кнопка "Отметить все прочитанными" — `ActionButton variant="primary"`
- CSR, за авторизацией

---

## Компоненты

---

### Общие Kumo-компоненты presentation

- Kumo `Input` — формы (`/auth`, `/profile`, `/seeds/:id`, `/seeds`, DevPanel)
- Kumo `Tabs` (`variant="underline"`) — табы рейтинга
- Kumo `Select` — выбор цветка в «Запросить семена»
- Kumo `LayerCard` — карточки FlowerCard и панели форм
- Kumo `Empty` — пустые состояния; Kumo `Loader` — загрузка; Kumo `Text` — заголовки, статусы, ошибки
- Kumo `Button` — основа `ActionButton` и иконочных кнопок; `Link` (`inline`/`current`) для прозы; `Badge` (`outline`) — бейджи страниц до пункта 2
- Все импорты granular (`@cloudflare/kumo/components/*`); цвета/шрифты/радиусы/тени — через токены из раздела «Токены темы»
- Свои классы примитивов (`app-*`) — unlayered в `app.css`, без `!important` и flat-hex в компонентах

### Примитивы layout

`presentation/layouts/page-layout.component.tsx` и классы в `app.css`: `PageContainer`/`.app-screen` (контейнер до 402px, центрирование, `min-height: 100dvh`, нижний отступ `--app-content-bottom`), `PageSection`/`.app-section` (отступ секций 28px), `SectionHeader`/`.app-section-head` + `.app-section-title` (заголовок 22px/700 italic и `ArrowLink`), `.app-page-padding` (поля 20px), токены `--app-nav-height`, `--app-nav-offset`, `--app-safe-bottom`, `--app-content-bottom`, `--app-devpanel-bottom`.

### ArrowLink

Переход между экранами: `RouterLink` с текстом и иконкой Phosphor (`ArrowRight` по умолчанию после текста, `direction="left"` — `ArrowLeft` перед текстом). Вид: inline-flex, pill `border-radius: var(--app-radius-full)`, фон `--app-brand-soft`, текст `--app-brand-text` 12px/600, иконка 14px; hover — `--color-kumo-tint`. Не используется для действий (для них `Button`/`ActionButton`).

---

### FlowerCard

Используется в garden preview, seeds grid, herbarium grid

```
┌───────────────────┐
│ (type-icon)       │  ← круглый бейдж с иконкой: Flower / Plant / Scroll — сверху-слева
│                   │
│    [image]        │  ← тёмная ботаническая плашка, изображение с mix-blend-mode: screen
│                   │
│ 10 FD    [Drop]   │  ← FD снизу-слева, статус снизу-справа
│ title             │  ← опционально, обрезка с многоточием
└───────────────────┘
```

**Варианты (type):**

| type | Иконка бейджа | Статус снизу-справа |
|------|---------------|---------------------|
| `flower` | `Flower` | `Drop` (fill, warning), если нуждается в поливе |
| `seed` | `Plant` | нет |
| `herbarium` | `Scroll` | нет |

**Основа:** Kumo `LayerCard` + круглый бейдж-иконка; пропорция `aspect-ratio: 188 / 286` (ширина/высота, не фиксированные px), фон `--color-kumo-base`, граница `--color-kumo-line`, радиус `--app-radius-lg`, тень `--app-shadow-sm`; медиа-плашка `--app-botanical-bg`, изображение `max-width: 88%`, `max-height: 86%`, `object-fit: contain`, `mix-blend-mode: screen`; заголовок `text-kumo-subtle`; `highlighted` — брендовое кольцо (2px inset `--color-kumo-brand`), как в утверждённом прототипе; плейсхолдер без изображения — иконка `Flower` на плашке; кликабельная карточка (`RouterLink`, если передан `to`).

---

### ActionButton

Обёртка над Kumo `Button` (`size="lg"`, `w-full`, `loading`/`disabled` — пропсы Kumo, `type`, `onClick`):

| variant | Вид Kumo | Применение |
|---------|----------|-----------|
| `primary` | primary (UIU blue `#009bff`, hover `#0040ff`) | Поделиться, Запросить полив, Выставить |
| `confirm` | primary (UIU blue; семантический алиас для полива/посева) | Полить, Посадить цветок |
| `secondary` | secondary (светлая с обводкой) | Посадить цветок в HeroBanner, второстепенные действия |
| `muted` | secondary | Скрыть, неактивные действия |

Ширина `100%` (без прежнего ограничения ширины), высота 48px, радиус `--app-radius-md` (14px), отступы 0 18px, типографика 15px/600, иконка в children 18px (`gap: 8px`); primary/confirm — сплошной UIU blue с hover UIU blue-dark (без градиентного дефолта Kumo), secondary — светлый фон, обводка `--app-line-strong`, hover `--color-kumo-fill-hover`. Для кнопок используются классы `.app-action-button*` на токенах, без `!important`.

---

### BottomNav

- Плавающая капсула по центру внизу (`fixed`, `left: 50%`, `transform: translateX(-50%)`), `bottom: calc(var(--app-nav-offset) + var(--app-safe-bottom))`, ширина `min(366px, calc(100vw - 24px))`, высота `var(--app-nav-height)` (64px), `z-30`, скругление 22px, `padding: 6px`, `bg color-mix(base 88%, transparent)` + `backdrop-filter: blur(18px)`, граница `--color-kumo-line`, тень `--app-shadow-md`
- 3 таба: Сад / Рейтинг / Профиль (`NavLink`, `aria-current="page"` от `NavLink`), иконки Phosphor `Flower`/`Trophy`/`User` (Regular; активный — Fill) + подпись
- Активный таб — `--app-brand-soft`, `font-semibold`, `--app-brand-text`; неактивный — `text-kumo-subtle`, hover — `--color-kumo-fill-hover`

---

### HeroBanner

- Секция без принудительной высоты 100dvh; padding 18px 20px 0, вертикальная композиция
- Хэдер: username (16px/700, `text-kumo-subtle`) + иконочная кнопка `PencilSimple` (`aria-label="Редактировать профиль"`, только свой сад) ; FD-баланс (60px/700 italic `text-kumo-strong`) + `FD` + `FD баланс`; метрики 12px через точку-разделитель
- Для чужого сада: `owner: @username` через `Link variant="inline"` с `RouterLink`
- Цветок: круглая тёмная плашка-халo 272px (`--app-hero-halo-bg`) + изображение 236px с `mix-blend-mode: screen`, `rotate(-7deg)`; без изображения — иконка `Flower`; под ним FD (19px/700) и строка `день роста: N` + статус полива с иконкой `Drop` (fill, warning)
- Статус операции — мелким текстом (`text-kumo-subtle`)
- CTA: `ActionButton variant="confirm"` + `Drop` — «Полить» (если нужен полив); `ActionButton variant="secondary"` + `Plant` — «Посадить цветок» (только свой сад); кнопки в столбец `gap: 10px`

---

### UserRow (Leaderboard)

```
[rank]  [avatar]  [username]   [score]
```

Строка — ссылка на `/garden/:id` (grid `44px 1fr auto`, `gap: 10px`, `padding: 12px var(--app-page-padding)`, `border-bottom: 1px solid var(--color-kumo-hairline)`), hover `bg-kumo-tint`; текущий пользователь — `bg-kumo-success-tint`; rank/score — 18px/700 `text-kumo-strong`; `first_name` — мелко `text-kumo-subtle`; sticky-строка рейтинга позиционируется над BottomNav через токены (`bottom` = высота бара + offset + safe-area), без жёстких смещений.

---

### DevPanel

- Только при `config.isDev`; `fixed` слева `left: 8px`, `bottom: var(--app-devpanel-bottom)` (над капсулой BottomNav), `z-40`, `max-width: var(--app-devpanel-max-width)` (260px), радиус `--app-radius-sm`, граница `--color-kumo-line`, фон `--color-kumo-base`, тень `--app-shadow-md`, мелкий текст 12px
- Все действия `/api/dev/*` сохраняются: выбор пользователя/`Сменить`, `+24h tick`, `Reset`, выдача семян (`flower_id`, `qty`, `Seeds`), статус; сворачивается/разворачивается через `<details>`/`<summary>`

---

## Тёмная схема

- Тёмные значения токенов применяются селектором `[data-mode="dark"]` (как в Kumo); `color-scheme: dark`
- Telegram-адаптер выставляет `document.documentElement.dataset.mode = "dark"` по `themeParams.isDark`; проверка в браузере — принудительной установкой атрибута после загрузки страницы (адаптер может сбросить его при пустом `backgroundColor` — это проверочный приём, не переключатель темы)
- Флоральные PNG с непрозрачным чёрным фоном показываются на тёмной ботанической плашке с `mix-blend-mode: screen`; серверные ассеты не меняются
