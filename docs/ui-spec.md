# UI Specification — Garden of the Goddess of Flowers

> Логика игры: `docs/game-logic.md` | Роуты и архитектура: `docs/planning.md`

---

## Design System

**Стиль:** дизайн-система Kumo (`@cloudflare/kumo` 2.22.0), дефолтные компоненты и токены темы (`https://kumo-ui.com/`); flat-переопределения и `border-radius: 0 !important` удалены  
**Шрифт:** Inter (`index.html`, `--font-sans` в `@theme`)  
**Иконки:** Unicode/ASCII-плейсхолдеры (без icon-библиотек), конкретные символы по-прежнему согласуются с дизайнером; в Kumo-компоненты передаются как ReactNode  
**Цвета и поверхности:** семантические токены Kumo по умолчанию — фон `bg-kumo-canvas`, поверхности `bg-kumo-base`/`bg-kumo-elevated`/`bg-kumo-recessed`/`bg-kumo-tint`, текст `text-kumo-default`/`text-kumo-subtle`/`text-kumo-strong`/`text-kumo-link`/`text-kumo-danger`/`text-kumo-success`, границы `border-kumo-line`/`border-kumo-hairline`, подсветка активного цветка/строки — `bg-kumo-success-tint`/`ring-kumo-success`. Тема Kumo поддерживает light/dark (`data-mode="dark"`), приложение сейчас использует light  
**Скругления и тени:** дефолтные радиусы и тени Kumo (`rounded-lg` у карточек, изображений и панелей; `LayerCard` даёт `rounded-lg`, `ring`, `shadow-xs`)  
**Корень и стили:** `#app { isolation: isolate; }`; в `app.css` порядок `@source` → `@import "@cloudflare/kumo/styles/tailwind"` → `@import "tailwindcss"`; в `@theme` только `--font-sans`

---

## Иконки (плейсхолдер → назначение)

| Буква в wireframe | Назначение | Финальный символ |
|-------------------|-----------|-----------------|
| P | Полить (watering action) | Unicode TBD |
| Z | Запросить полив (request watering) | Unicode TBD |
| S | Семя (seed type badge) | Unicode TBD |
| H | Гербарий (herbarium type badge) | Unicode TBD |
| E | Глаз / Выставить (view/exhibit) | Unicode TBD |
| PE | Карандаш / Редактировать (edit) | Unicode TBD |

> Все иконки — минимальные Unicode-символы, без SVG/icon font. Стиль: ASCII-арт уровня `→`, `✕`, `▲`.

---

## Навигация

**Bottom Tab Bar** — фиксированный, высота 101px, фон `bg-kumo-recessed`, верхняя граница `border-kumo-line`; активный таб — `bg-kumo-tint`, `font-semibold`, `text-kumo-brand` (и `aria-current` от `NavLink`)

| # | Таб | Роут |
|---|-----|------|
| 1 | Сад | `/home` (свой) |
| 2 | Рейтинг | `/leaderboard` |
| 3 | Профиль | `/profile` |

> Лента (`/feed`) — **не реализуется** до появления backend-поддержки. Таб зарезервирован в бэклоге.

---

## Страницы

---

### 1. Home / Сад (`/home` — свой, `/garden/[id]` — чужой)

Главный экран. При просмотре чужого сада (`/garden/[id]`) — те же блоки, кнопки редактирования скрыты.

#### Hero (100vh)

- Имя пользователя (крупно)
- Баланс FD — **самая крупная цифра** в хэдере
- Вторичные метрики (мелко): `120 дней роста`, `2548 поливов`
- Иконка-кнопка [PE] — редактировать профиль (только свой сад)
- Активный цветок — большое изображение по центру
  - На изображении снизу: сумма FD (заработано цветком всего)
  - Кнопка [P] — Полить (если сегодня ещё не поливал)
  - **Выбор цветка для hero:** показывается цветок с максимальным `day` (= самый долгорастущий). Total FD цветка = `day*(day+1)/2` — монотонно растёт с `day`, хранить отдельно не нужно. Клиент сортирует результат `GET /api/flowers/user/:id` по `day DESC`, берёт первый.
- **[Посадить цветок]** — `ActionButton variant="confirm"` (Kumo `Button primary`), внизу hero над BottomNav, всегда видна без скролла

> При просмотре чужого сада (`/garden/[id]`): вместо [PE] — аннотация `owner: @username` (ссылка на профиль). Кнопка "Посадить" скрыта.

#### Seeds preview

- Заголовок: `семена`
- 3 карточки (FlowerCard, type=seed) в строку или 2-column сетку
- Ссылка **Смотреть все →** → `/seeds`

#### Herbarium preview

- Заголовок: `гербарий`
- 3 карточки (FlowerCard, type=herbarium)
- Ссылка **Смотреть все →** → `/herbarium`

---

### 2. Seeds — Все семена (`/seeds`)

Полный инвентарь семян текущего пользователя.

**Layout:** 2-column card grid (FlowerCard, type=seed), скролл  
**Empty state:** "У вас пока нет семян" + текст о том, как получить (каждые 7 дней с живого цветка)

---

### 3. Seed Detail — Семя (`/seeds/[id]`)

**Layout:**
- Большое изображение (336×446, или aspect-ratio 336/446)
- Badge [S] сверху-слева на изображении
- Кнопки:
  - **[Посадить цветок]** — `confirm` → Kumo `primary` — засевает семя как новый цветок
  - **[Поделиться]** — `primary` → Kumo `primary` — передать семя другому пользователю
- Блок описания (серый фон) — флейвор-текст / лор
- Мета: `Приобретено: DD.MM.YYYY`, `От: @username`

---

### 4. Flower Detail — Живой цветок (`/flower/[id]`)

Детальная страница активного (живого) цветка.

**Аннотация:** `owner: @username` — ссылка на `/garden/[id]`

**Layout:**
- Большое изображение
- Badge типа цветка (иконка цветка) — сверху-слева
- `10 FD` — внизу изображения (сколько заработано цветком за всё время)
- Кнопки (доступны **всем пользователям**, включая владельца):
  - **[Полить]** — `confirm` → Kumo `primary` — полить цветок (раз в день на пользователя)
  - **[Запросить полив]** — `primary` → Kumo `primary` — уведомить других о необходимости полива
- Стата: `Посажен: DD.MM.YYYY`, `Принес за все время: XXXX FD`

> Полив доступен всем — и владельцу, и гостям. "Запросить полив" отправляет уведомление/запрос (механика нотификаций уже в API).

---

### 5. Herbarium — Гербарий (`/herbarium`)

Коллекция мёртвых цветков пользователя.

**Layout:**

#### Витрина (публичная)
- Крупное изображение последнего/избранного цветка вверху
- Badge [H] сверху-слева на изображении
- 2-column card grid (FlowerCard, type=herbarium) — только публичные

#### Скрытые
- Разделитель с лейблом `Скрытые`
- Те же карточки — цветки, которые пользователь скрыл из витрины
- **Видны только владельцу.** При просмотре чужого гербария (`/garden/[id]` → herbarium preview) скрытые не показываются.

**Empty state:** "Ваш гербарий пуст — здесь будут жить воспоминания о цветках"

---

### 6. Herbarium Flower — Мёртвый цветок (`/herbarium/[id]`)

**Layout:**
- Большое изображение
- Badge [H] сверху-слева
- Кнопка (toggle):
  - Если скрыт: **[Выставить]** — `primary` → Kumo `primary` — добавить в публичную витрину
  - Если выставлен: **[Скрыть]** — `muted` → Kumo `secondary` — убрать из витрины
- Стата:
  - `Принес за все время: XXXX FD`
  - `Посажен: DD.MM.YYYY`
  - `Умер: DD.MM.YYYY`

---

### 7. Leaderboard — Рейтинг (`/leaderboard`)

**Табы:** `FD` | `Дней подряд` | `Семена`

> Таб "Поливы" (Верда) — **в бэклоге**, не реализуется сейчас.

**Layout per tab:**
- Список строк: `[rank] [avatar] [username]   [score]`
- Строка текущего пользователя **выделена** (sticky снизу над BottomNav, `bg-kumo-success-tint`)
- CSR SPA (SSR вне области)

---

### 8. Profile (`/profile`)

- Username, FD-баланс
- Кнопка редактировать имя [PE]
- (Детали wireframe не финализированы)

---

### 9. Auth (`/auth`)

- Форма: логин / регистрация (переключение), Kumo `Input` + `Button`; `autocomplete`/`name` для браузерного автозаполнения
- CSR SPA (SSR вне области)

---

### 10. Notifications (`/notifications`)

- Лента событий: кто полил, умер цветок, получено семя
- Кнопка "Отметить все прочитанными"
- CSR, за авторизацией

---

## Компоненты

---

### Общие Kumo-компоненты presentation

- Kumo `Input` — формы (`/auth`, `/profile`, `/seeds/:id`, `/seeds`, DevPanel)
- Kumo `Tabs` (`variant="underline"`) — табы рейтинга
- Kumo `Select` — выбор цветка в «Запросить семена»
- Kumo `LayerCard` — карточки FlowerCard и панели форм
- Kumo `Badge` (`variant="outline"`) — бейджи типа `[S]`/`[H]`/`✿` на изображениях
- Kumo `Empty` — пустые состояния; Kumo `Loader` — загрузка; Kumo `Text` — заголовки, статусы, ошибки
- Kumo `Link` с `render={<RouterLink to=... />}` — текстовые ссылки; `Button` — действия
- Все импорты granular (`@cloudflare/kumo/components/*`), стили/токены — из дефолтной темы Kumo

---

### FlowerCard

Используется в: garden preview, seeds grid, herbarium grid

```
┌───────────────────┐
│ [type-icon]       │  ← Kumo Badge outline: S / H / (цветок) — сверху-слева
│                   │
│    [image]        │
│                   │
│ 10 FD    [P/Z]   │  ← FD снизу-слева, статус-иконка снизу-справа
└───────────────────┘
```

**Варианты (type):**

| type | type-icon | Статус снизу-справа |
|------|-----------|---------------------|
| `flower` | иконка цветка | [P] если нуждается в поливе |
| `seed` | [S] | нет |
| `herbarium` | [H] | нет |

**Основа:** Kumo `LayerCard` (`rounded-lg`, `bg-kumo-base`, `ring-kumo-line`, `shadow-xs`) + `Badge outline`; заголовок `text-kumo-subtle`; подсветка `highlighted` — `ring-2 ring-kumo-success`; плейсхолдер изображения — `bg-kumo-elevated`/`text-kumo-subtle`. Размеры: ~149×230px (карточка в 2-column grid, контейнер 402px; в превью — 3-column сетка).

---

### ActionButton

Обёртка над Kumo `Button` (`size="lg"`, `w-full`, `loading`/`disabled` — пропсы Kumo):

| variant | Kumo Button | Применение |
|---------|-------------|-----------|
| `primary` | `primary` (brand Kumo) | Поделиться, Запросить полив, Выставить |
| `confirm` | `primary` (семантический алиас для полива/посева; у Kumo нет отдельного success-варианта кнопки) | Посадить цветок, Полить |
| `muted` | `secondary` | Скрыть, неактивные действия |

Ширина: `100%`, `max-width: 363px`, центрируется в контейнере 402px (отступы 20px по бокам)  
Высота/типографика: по Kumo `Button size="lg"` (40px, 14px Kumo base)  
Кастомные CSS-классы и `!important` для кнопок не используются.

---

### BottomNav

- Фиксированный внизу (`fixed inset-x-0 bottom-0`, `z-30`), высота `101px`, фон `bg-kumo-recessed`, `border-t border-kumo-line`
- 3 таба: Сад / Рейтинг / Профиль (`NavLink`, `aria-current="page"`)
- Каждый таб: Unicode-иконка + текстовый лейбл
- Активный таб — `bg-kumo-tint`, `font-semibold`, `text-kumo-brand`

---

### HeroBanner

- Минимальная высота `100dvh`
- Хэдер: username (Kumo `Text variant="heading" size="lg"`) + FD-баланс (`text-6xl font-bold text-kumo-strong`) + мелкие метрики (`text-kumo-subtle`)
- Кнопка [PE] — Kumo `Button variant="secondary" size="sm"` (только свой сад)
- Изображение цветка — центр, большое; плейсхолдер `bg-kumo-elevated`/`text-kumo-subtle`
- FD-сумма под изображением
- CTA [Посадить цветок] — `ActionButton variant="confirm"` (Kumo `primary`), в нижней части hero над BottomNav

---

### UserRow (Leaderboard)

```
[rank]  [avatar]  [username]   [score]
```

Строка — ссылка на `/garden/:id` (grid `44px 1fr auto`, `border-b border-kumo-hairline`), текущий пользователь — `bg-kumo-success-tint`; sticky-строка закреплена над BottomNav (`bottom: 101px`).

---

## Open Questions

1. **Иконки:** какие именно Unicode-символы использовать? Решение с дизайнером (в этом переезде на Kumo плейсхолдеры сохранены).
2. **Profile-страница:** wireframe не финализирован — нужна отдельная итерация.
