---
status: done
topics: [garden, circle, ui, design, kumo, uiu]
---
# 2026-12-25 — circle: миграция 11 страниц (пункт 2) выполнена и принята

Продолжение мастер-плана `journal/plans/2026-12-24.master.circle-design-polish.md` (пункт 2) по плану `journal/plans/2026-12-25_circle-design-pages.md`, решения D1/D2 в `journal/backlog/2026-12-25_circle-design-pages-base.md` и `journal/backlog/2026-12-25_circle-design-pages-scope.md`; работа в новом worktree `/home/iwwwanow/Projects/iwwwanow_garden-wt-design-pages` (ветка `feat/circle-design-pages` от `feat/circle-design-foundation` `8bb44cef`); базовый `feat/circle-design-foundation` в `wt-design`, журнал в `wt-master` (`master`), основной checkout с dirty sphere не трогали.

### Сделанное
- Worktree `/home/iwwwanow/Projects/iwwwanow_garden-wt-design-pages`, ветка `feat/circle-design-pages` от `8bb44cef`; установка `NODE_AUTH_TOKEN=$(gh auth token) bun install --frozen-lockfile` в `apps/circle`; базовые и итоговые `typecheck/lint/test/build` зелёные.
- В `apps/circle/src/infrastructure/presentation/styles/app.css` добавлены token-based классы страничных паттернов (только существующие токены, без новых цветов/радиусов/hex): `app-page-head`/`app-page-title`, `app-state`/`app-state--error`, `app-detail-media`/`app-detail-media-link`/`app-detail-badge`/`app-detail-fd`, `app-meta-list`, `app-divider-label`, `app-form-card`/`app-form-stack`, `app-list-row`/`app-list-row--unread`/`app-list-row-date`, `app-sticky-row`, `app-screen--bare`, `app-screen--with-sticky` (нижний отступ `calc(var(--app-content-bottom) + 8px + 56px)`; фактическая высота sticky-строки 53px).
- Все 11 страниц в `components/pages/` (`auth`, `flower-detail`, `garden`, `herbarium-detail`, `herbarium`, `home`, `leaderboard`, `notifications`, `profile`, `seed-detail`, `seeds`) переведены на `PageContainer`/`PageSection`/`SectionHeader`/`ArrowLink`/`ActionButton`/`FlowerCard`/`UserRow`/`Link variant="inline"` и `app-*` паттерны; ушли `max-w-[402px]`, `pb-[125px]`/`pb-[130px]`/`pb-[150px]`, `bottom-[101px]`/`bottom-[110px]`, `px-5`, `py-4`, `mx-5`, `my-3`, `Badge variant="outline"`, `bg-kumo-elevated` у деталей, `BottomNav`-резерв на `/auth`; тексты, маршруты, логика, оба режима `/auth` и `DevPanel` сохранены.
- `docs/ui-spec.md` актуализирован на английском по коду (исходный документ был на русском; владелец/план требовали English): фактические экраны 1–10, компоненты, новые `app-*` классы страничных паттернов, перечень `Link variant="plain"` пуст, удалены устаревшие `Badge (outline)` и вайрфрейм-описания; структура и разделы сохранены.
- Коммиты в ветке `feat/circle-design-pages` (локально, без push/PR): `e03bbf6d` `refactor(circle): migrate pages to design tokens and patterns`, `f53dab1b` `docs(circle): sync UI spec with migrated pages`.
- Приёмка: скриншоты и `/tmp/opencode/circle-design-pages-check/README.md` показаны владельцу, владелец ответил «отлично» (раунд 1 из максимум 2).
- Итоговая заметка: `journal/backlog/2026-12-25_circle-design-pages-run.md`; пункт 2 мастер-плана отмечен `[x]`, мастер-план закрыт, план пункта 2 `status: done`.

### Решения
- D1: база ветки — новая `feat/circle-design-pages` в новом worktree от `feat/circle-design-foundation` (`8bb44cef`) без ожидания мержа/push пункта 1 (стековая ветка).
- D2: страничные паттерны — token-based `app-*` классы в `app.css` без новых компонентов/цветов/радиусов; D3: сохранять поведение/тексты/структуру и актуализировать спеку по фактическим экранам.
- Спека `docs/ui-spec.md` переписана на английском по требованию плана/владельца; UI-тексты в ней сохранены как есть.
- Новых зависимостей нет; скриншоты/харнесс не коммитились; push/PR/переписывание истории не выполнялись.

### Проверки
- `cd apps/circle && bun run typecheck && bun run lint && bun run test && bun run build` — зелёные (43 pass), до и после миграции.
- `rg` по старым литералам в `components/pages` (`max-w-[402px]|pb-\[125px\]|pb-\[130px\]|pb-\[150px\]|bottom-\[101px\]|bottom-\[110px\]|px-5|py-4|mx-5|my-3|Badge`) пуст; по всему `presentation` `variant="plain"|\[[A-Z]{1,2}\]|✿|▲|●|→|←` пуст; в новых правилах `app.css` нет hex/`[Npx]`; `git diff --check` чист.
- Diff-границы `apps/server`, `docs/openapi.json`, `apps/circle/src/infrastructure/generated/openapi.types.ts` пусты; `wt-design` и основной checkout не изменялись.
- Dev-стенд: Go server `APP_ENV=development HOST=127.0.0.1 PORT=8080 DB_PATH=/tmp/opencode/circle-design-pages-check/garden-dev.db JWT_SECRET=dev-local-secret` + Vite `SERVER_HOST=127.0.0.1:8080 bun run dev -- --host 127.0.0.1 --port 5173`, временная SQLite и скриншоты только в `/tmp/opencode/circle-design-pages-check/`; стенд остановлен.
- Датасет `seed.mjs`: фаза A до единственного `POST /api/dev/tick` (`dried` посадил rose без полива → tick высушил и дал `flower_dried`), фаза B после tick (`alice` — семена rose/tulip/daisy, посадила rose, полит `bob` → `flower_watered`, `bob` — свой полит rose и `seeds_requested`; `empty` — посадил стартовое семя без полива, гербарий и уведомления пусты); `POST /api/flowers/:id/request-watering` не вызывался, чтобы не сломать пустые уведомления `empty`. Ожидаемые уведомления зафиксированы в README.
- CDP `Fetch.fulfillRequest` использован только для недостижимых штатно пустых состояний: `/seeds` (`GET /api/seeds` → `[]`), seeds preview на `/home` (`GET /api/me` с `seeds: []`), `/leaderboard` (`GET /api/leaderboard` → `[]`); сервер и БД не менялись.
- CDP-харнесс `harness.mjs` (Chromium headless, 390×844 DSF 2, `dataset.mode="dark"` после загрузки): 32 состояния светлая/тёмная × fullPage + viewport = 128 PNG в `/tmp/opencode/circle-design-pages-check/`; README с таблицей состояний/фактов; `checks.json`/`checks-full.json`, `checks-viewport.json`.
- Overflow `scrollWidth - innerWidth === 0` и `body.scrollWidth - innerWidth === 0` для всех состояний и свипа 18 маршрутов × 320/390/402 (54 записи); `/auth` без BottomNav/DevPanel; тёмные токены проверены в каждом состоянии (`canvas #141414`, `brand #009bff`, `ink #e0e0e0`), светлые (`#f2f2f2`, `#009bff`, `#292929`); Roboto Condensed 400/700/700 italic загружены; ошибок консоли/страницы нет, кроме известного 404 `/favicon.ico`.
- Sticky-строка рейтинга: высота 53px, `main` padding-bottom 164px, sticky bottom == navTop, последняя строка списка выше sticky на 320/390/402 (включая прокрутку вниз), overflow 0; DevPanel bottom 756 ≤ navTop 768.
- Скриншоты приняты владельцем 2026-12-25 («отлично», раунд 1).

### Подводные камни
- `.tsx` не линтуется ESLint, `noUnusedLocals` выключен — неиспользуемые импорты после удаления `Badge`/`Text`/`Link`/`RouterLink`/`LayerCard` проверялись вручную.
- `POST /api/dev/tick` глобальный и на UTC-дату одноразовый: датасет разведён на фазы A/B; после посадки стартового семени строка семени остаётся с `quantity=0`, поэтому пустые `/seeds` и seeds preview на `/home` снимались CDP-подменой; пустой `/leaderboard` недостижим при авторизованном пользователе — тоже CDP-подмена.
- `POST /api/flowers/:id/request-watering` рассылает `watering_requested` всем остальным пользователям — не вызывался до снятия пустых уведомлений `empty`.
- В full-page CDP-скриншотах фиксированные `BottomNav`/`DevPanel` попадают в положение первого вьюпорта (артефакт full-page); дополнительно сняты `*-viewport.png` 390×844.
- Telegram-адаптер может сбросить `dataset.mode` — атрибут выставлялся после загрузки и проверялись вычисленные токены.
- Rose PNG имеет почти чёрный фон (8,6,9): с `mix-blend-mode: screen` на ботанической плашке остаётся едва заметная рамка исходного изображения — как в `HeroBanner`/`FlowerCard` пункта 1; ассеты не менялись. Tulip/daisy — полноформатные фото.
- DevPanel (dev-only, `z-40`) на `/leaderboard` слева визуально накладывается на sticky-строку (как и раньше), но не перекрывает `BottomNav` (bottom 756 ≤ navTop 768).

### Остаток
- Ветка `feat/circle-design-pages` стековая (D1): после публикации/мержа пункта 1 перед публикацией пункта 2 нужно влить обновлённый `master` в ветку (без force push); порядок публикации и push/PR — только по отдельному согласию владельца; сейчас всё локально, без push.
- Пункт 2 мастер-плана закрыт; оба пункта мастера `journal/plans/2026-12-24.master.circle-design-polish.md` выполнены.
- По фидбэку владельца 2026-12-25 заведены отдельные backlog-заметки: `journal/backlog/2026-12-25_circle-watering-request-picker.md` (выбор пользователя вместо ввода имени и запрос полива из чужого профиля) и `journal/backlog/2026-12-25_circle-leaderboard-redesign.md` (пересмотреть рейтинг целиком).
- Журнальные правки — в `wt-master` (`master`), локальные коммиты без push.
