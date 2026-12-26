---
status: open
topics: [garden, circle, ui, design, kumo, uiu]
---
# 2026-12-25 — circle: дизайн-фундамент реализован и принят (UIU, Roboto Condensed, 188/286)

Продолжение мастер-плана `journal/plans/2026-12-24.master.circle-design-polish.md` (пункт 1) по плану `journal/plans/2026-12-24_circle-design-foundation.md`; запуск `journal/runs/2026-12-25_circle-design-foundation.md` (16:28–17:12 MSK, бюджет 2 ч до 18:30, mode force). Владелец утвердил направление v2 2026-12-25 (`journal/backlog/2026-12-25_circle-design-direction-approved.md`, Q1/Q2 закрыты). Работа в `/home/iwwwanow/Projects/iwwwanow_garden-wt-design` (ветка `feat/circle-design-foundation` от локального `master` `07a63733`); основной checkout `/home/iwwwanow/Projects/iwwwanow_garden` на `feat/sphere-gpu-lab` (dirty) не трогали; журнал — в `/home/iwwwanow/Projects/iwwwanow_garden-wt-master` (`master`).

### Сделанное
- Ревью плана перед возобновлением (вместо раунда 2) — от `plan-reviewer` вердикт «готов с правками», замечания внесены: источник TTF, полная таблица токенов-эталонов в `docs/ui-spec.md`, CDP-скриншоты, существующий worktree `wt-design`, `highlighted` брендовым кольцом, 188/286 только у `FlowerCard`, расширенная приёмка спеки. Отклонённых нет.
- `git fetch origin`: `origin/master` = `1afd3f2e`, локальный `master` ahead docs-коммитами; worktree создан от локального master.
- `docs/ui-spec.md` переписан под направление v2: полная таблица Kumo-токен → UIU light/dark, Roboto Condensed, 188/286, сетка/иконки/Phosphor, BottomNav-капсула, правила кнопок/переходов (перечень plain-ссылок пуст), тёмная схема.
- `apps/circle/src/infrastructure/presentation/styles/app.css` — unlayered override `:root, [data-theme="kumo"]` и `[data-mode="dark"]` после импортов Kumo (Kumo объявляет токены в `@theme` и `@layer base`, в `@theme` override не класть), UIU-палитра, радиусы/тени/шкала отступов, токены `--app-nav-height` 64px/`--app-nav-offset` 12px/`--app-safe-bottom`/`--app-content-bottom`/`--app-devpanel-bottom`, layout-классы.
- Self-host 4 TTF Roboto Condensed (Apache 2.0, файлы из `/tmp/opencode/circle-design-direction/assets/`) в `apps/circle/public/fonts/` + `LICENSE.txt`; `apps/circle/index.html` — без Google Fonts, preload шрифтов, `viewport-fit=cover`.
- Добавлены `ArrowLink` (`arrow-link.component.tsx`) и layout-примитивы `PageContainer`/`PageSection`/`SectionHeader` (`layouts/page-layout.component.tsx`); обновлены `ActionButton` (primary/confirm/secondary/muted, 48px, radius 14, центрирование, primary #009bff/hover #0040ff), `BottomNav` (Phosphor Flower/Trophy/User, Fill активный, капсула 64px + safe-area, aria-current от NavLink), `FlowerCard` (188/286, тёмная ботаническая плашка + screen, круглый бейдж, Drop статус, inset brand ring для highlighted), `HeroBanner`, `UserRow`, `DevPanel`.
- Фидбэк владельца на первый раунд скриншотов: иконка карандаша съехала, в профиле остался `[PE]` — найти и убрать все похожие места. Исправлено: `.app-icon-button`/`.app-action-button` центрируют контент (`dx=0, dy=0`), все Phosphor-иконки перепроверены; по всему `presentation` (включая страницы) убраны `[PE]`, `[P]`, `[Z]`, `[S]`, `[H]`, `[E]`, `✿`, `→`, `←` и `Link variant="plain"` — заменены иконками/`ArrowLink`/`Link variant="inline"` (профиль: PencilSimple в «Сохранить имя», ArrowLink «Уведомления», inline `/home`; страницы home/garden/seed/flower/herbarium/notifications тоже получили ArrowLink/иконки). Второй раунд — владелец ответил «Принято — закрыть пункт 1».
- Коммиты в ветке `feat/circle-design-foundation` (локально, без push): `d6cf79fb` (спека), `2fafa756` (реализация), `1a9224d5` (синхронизация спеки), `82c7bb65` (центрирование иконок и page placeholders), `8bb44cef` (Bell для запроса полива в спеке). Журнал в `master` (`wt-master`): `0c3c76d3` (закрытие пункта 1; master ahead 6 локальных docs-коммитов, без push). Итоговая заметка: `journal/backlog/2026-12-25_circle-design-foundation-run.md`; пункт 1 мастер-плана отмечен `[x]`, дочерний план `status: done`.

### Решения
- UIU-палитра (`--BLUE #009bff`, hover `#0040ff`, серые UIU, статусные green/orange/red только по необходимости).
- Тёмная производная UIU (в браузере проверяется принудительным `dataset.mode="dark"` после загрузки, переключателя темы нет).
- Roboto Condensed self-host 400/700 + italic 300/700, fallback `"Helvetica Neue Condensed", system-ui, sans-serif`.
- Карточки 188/286 — отношение, в пункте 1 только `FlowerCard` (сетки страниц — пункт 2).
- BottomNav капсула 64px + `env(safe-area-inset-bottom)`, `viewport-fit=cover`.
- Действие — `Button`/`ActionButton`, переход — `ArrowLink`/кликабельная карточка, в прозе `Link variant="inline"`, `Link variant="plain"` не используется.
- Флоральные PNG на тёмной плашке + `mix-blend-mode: screen`.
- Kumo primary использует inline CSS-переменные `--kumo-button-emphasis-*` и градиентный span, поэтому для сплошного #009bff/hover #0040ff переданы style-переменные и CSS-классы `.app-action-button--primary`.

### Проверки
- `NODE_AUTH_TOKEN=$(gh auth token) bun install --frozen-lockfile`, `bun run typecheck`, `bun run lint`, `bun run test` (43 pass), `bun run build` зелёные.
- Computed values в собранном CSS: light canvas `#f2f2f2`, dark `#141414`, brand `#009bff`, ink `#292929`/`#e0e0e0`, hover primary `#0040ff`; карточки ratio 0.657 (188/286), overflow 0 на 320/390/402; self-host шрифты загружены, внешних origin нет.
- Скриншоты app и SSR-харнесса (`renderToStaticMarkup` + собранный CSS вне репозитория) в `/tmp/opencode/circle-design-check/` (`README.md`, `01`–`12`, `20-states-*`); консоль: только 404 `/favicon.ico`.
- Diff-границы `apps/server`, `docs/openapi.json`, `apps/circle/src/infrastructure/generated/openapi.types.ts` пусты. Относительные ссылки в планах/заметках проверены; `git diff --check` чист; стенд остановлен.

### Подводные камни
- `.tsx` не линтуется ESLint, `noUnusedLocals` выключен — импорты проверять вручную.
- Kumo `Button` не центрирует контент по умолчанию (`flex w-max`, обёртка `span.contents`) — нужны `justify-content:center` на `.app-action-button`/`.app-icon-button`; Kumo `Button` primary задаёт inline CSS-переменные и градиентный span — переопределять через переменные/классы, без `!important`.
- Unlayered CSS перекрывает Tailwind-слои, `@theme`-override проигрывает Kumo `@layer base`.
- Desktop headless Chromium не показывает safe-area (inset=0) — проверять наличие токена/`calc` в собранном CSS.
- У страниц до пункта 2 остались старые page-level отступы/сетки и sticky-строка рейтинга `bottom-[101px]`, `pb-[125px]`/`pb-[150px]` — известное временное расхождение, не расширять пункт 1.
- Favicon 404 — отсутствует в проекте, не ошибка приложения; при `dataset.mode="dark"` адаптер Telegram может сбросить атрибут, выставлять после загрузки.
- В основном checkout остаётся старый untracked master-план — не трогать; ветка пункта 1 не влита в master и не запушена.

### Остаток
- Пункт 2 мастер-плана — миграция всех 11 страничных компонентов на примитивы/токены/иконки/семантику, актуализация `docs/ui-spec.md` по экранам, скриншот-чеклист всех 11 маршрутов + `/auth` оба режима + DevPanel (пустые состояния, рейтинг 3 таба, чужой сад, тёмная схема), отдельный `log-work-plan` и отдельная ветка/worktree от `master` после решения по мержу/публикации пункта 1.
- Пункт 3 старого мастер-плана (клиентская авторизация) не входил. Push/PR не выполнялись.
- Точка продолжения: `$log-work-plan agent` для пункта 2; ветка пункта 1 остаётся локально в `iwwwanow_garden-wt-design` (чистая, HEAD `8bb44cef`), журнал — в `wt-master` (`0c3c76d3`, чистая).
