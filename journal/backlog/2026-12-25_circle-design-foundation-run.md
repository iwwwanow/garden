---
status: done
topics: [garden, circle, ui, design, kumo, uiu]
---
# 2026-12-25 — Итог запуска: circle, дизайн-фундамент (пункт 1)

Запуск `../runs/2026-12-25_circle-design-foundation.md` по мастер-плану `../plans/2026-12-24.master.circle-design-polish.md` (пункт 1) и плану `../plans/2026-12-24_circle-design-foundation.md`. Направление v2 зафиксировано в `docs/ui-spec.md`: полная таблица токенов UIU light/dark, Roboto Condensed self-host, пропорция карточек 188/286, иконки Phosphor, BottomNav-капсула 64px + safe-area, правила действий/переходов.

Реализованы токены/примитивы в `apps/circle/src/infrastructure/presentation/styles/app.css`, self-host Roboto Condensed в `apps/circle/public/fonts/` + `apps/circle/index.html` (`viewport-fit=cover`, без Google Fonts), общие компоненты `ActionButton`/`ArrowLink`/`BottomNav`/`FlowerCard`/`HeroBanner`/`UserRow`/`DevPanel` и layout-примитивы `PageContainer`/`PageSection`/`SectionHeader`. По фидбэку владельца: центрированы иконки карандаша и контент кнопок (`dx=0, dy=0`); по всему `presentation`, включая страницы, убраны `[PE]`, `[P]`, `[Z]`, `[S]`, `[H]`, `[E]`, `✿`, стрелки `→`/`←` и `Link variant="plain"` — заменены Phosphor-иконками, `ArrowLink` и `Link variant="inline"`.

Проверки: `typecheck`, `lint`, `test` (43 pass), `build` зелёные; вычисленные значения токенов в собранном CSS соответствуют спеке; overflow 0 на 320/390/402px; светлая и тёмная (принудительный `dataset.mode="dark"`) схемы проверены; self-host шрифты загружены, внешних origin нет; скриншоты в `/tmp/opencode/circle-design-check/` (`01`–`12`, `20-states-*`, README); единственная ошибка консоли — 404 `/favicon.ico`; diff-границы `apps/server`, `docs/openapi.json`, `openapi.types.ts` пусты.

Ветка `feat/circle-design-foundation` в `/home/iwwwanow/Projects/iwwwanow_garden-wt-design`; локальные коммиты без push: `d6cf79fb`, `2fafa756`, `1a9224d5`, `82c7bb65`, `8bb44cef`; журнальные правки — локально в `master` (`/home/iwwwanow/Projects/iwwwanow_garden-wt-master`). Ограничения/точка продолжения: полная миграция страниц (заголовки, отступы, сетки, sticky-смещение рейтинга, layout форм/деталей) — пункт 2 мастер-плана, отдельный `log-work-plan` и ветка; push/PR не выполнялись (только по отдельному согласию). Скриншоты и SSR-харнесс не коммитились.
