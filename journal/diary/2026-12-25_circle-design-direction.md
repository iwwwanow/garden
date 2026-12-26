---
status: open
topics: [garden, circle, ui, design, kumo, uiu]
---
# 2026-12-25 — circle: направление дизайна утверждено (UIU, Roboto Condensed, карточки 188/286)

Сессия по мастер-плану `journal/plans/2026-12-24.master.circle-design-polish.md` (пункт 1, дизайн-фундамент): запуск `journal/runs/2026-12-24_circle-design-polish.md` (2 ч бюджета, `force`, 2026-12-24 22:15–2026-12-25 00:15 MSK; завершён `paused` после истечения бюджета). Работа шла в изолированном worktree `/home/iwwwanow/Projects/iwwwanow_garden-wt-master` (`master`); основной checkout `/home/iwwwanow/Projects/iwwwanow_garden` на `feat/sphere-gpu-lab` с чужой dirty-работой не трогали. Итог: направление v2 утверждено владельцем, Roboto Condensed — self-host; код `apps/circle` и `docs/ui-spec.md` не менялись.

### Сделано
- Создан дочерний план пункта 1 `journal/plans/2026-12-24_circle-design-foundation.md` (11 шагов, 4 фазы, Q1/Q2); мастер-план `journal/plans/2026-12-24.master.circle-design-polish.md` получил ссылку на план, раздел «Отложенные вопросы» и обновлённые решения/риски; строка про мастер-план добавлена в `journal/planning.md`.
- Прототип v1 «Ботанический сад» и скриншоты собраны вне репозитория в `/tmp/opencode/circle-design-direction/`: `styleguide.html/png`, `home.html/png`, `home-dark.html/png`, `home-full.png`, README. Владелец принял композицию, но попросил: палитра — из `iwwwanow_uiu` (синий акцент `--BLUE #009bff`, hover `--BLUE-DARK #0040ff`, остальное светло-серые UIU; green/orange/red только для статусов), шрифты — Roboto Condensed из UIU, пропорция карточек — `188/286` (отношение, не размеры).
- Владелец подтвердил вариант A: не добавлять новый пункт мастер-плана и не создавать новый дочерний план, а обновить существующий пункт 1 и его дочерний план. Прототип v2 пересобран: палитра UIU, Roboto Condensed 400/700 + italic 300/700 (для прототипа локально в `assets/`), карточки `188/286` в home и стилегайде; тёмная схема — производная UIU grayscale + blue (в UIU готовой тёмной темы нет), проверена на `home-dark.png`. Владелец утвердил v2 («макет утверждаю. отлично выглядит») и выбрал self-host Roboto Condensed в `apps/circle/public/fonts/` через `apps/circle/index.html` (не Google Fonts); тёмная производная UIU включена в утверждённый макет (в браузере).
- Заметки: `journal/backlog/2026-12-24_circle-design-direction.md` (Q1 v1), `2026-12-25_circle-design-direction-uiu.md` (правки UIU, status done), `2026-12-25_circle-design-flow-a.md` (вариант A, done), `2026-12-25_circle-design-direction-approved.md` (утверждение v2 и self-host), `2026-12-24_circle-design-polish-run.md` (итог запуска). Q1/Q2 в плане закрыты 2026-12-25.
- Коммиты в `master` (worktree `iwwwanow_garden-wt-master`, без push): `112bf13d` (план, запуск, Q1), `4289ffc9` (правки UIU), `0ff177d4` (план/заметки v2), `8dfcb5f1` (утверждение v2 и self-host; на момент записи). В основном checkout остались свои dirty-файлы и untracked старый `journal/plans/2026-12-24.master.circle-design-polish.md` — не трогали; при будущем мердже `master` учесть возможный конфликт untracked-файла.

### Решения
- Палитра UIU: `--BLUE #009bff`, hover `--BLUE-DARK #0040ff`; светло-серые `--WHITE #fff`, `--LIGHT #e0e0e0`, `--MEDIUM #a4a4a4`, `--DARK #535353`, `--BLACK #000` и ступени `theme/palette.css`; другие цвета только для статусов. Остаёмся на `@cloudflare/kumo` 2.22.0 с override семантических токенов.
- Шрифт Roboto Condensed (UIU) 400/700 + italic 300/700; self-host в `apps/circle/public/fonts/`, без Google Fonts и без нового npm-пакета.
- Карточки — пропорция `188/286` (отношение, не фиксированные размеры), в том числе `FlowerCard` и превью-сетки.
- Тёмная схема — производная UIU (готовой нет), включается в браузере по утверждённому v2; Telegram-dark проверяется отдельно; safe-area требует `viewport-fit=cover` в `apps/circle/index.html`.
- Флоральные PNG `apps/server/assets/flowers/season1_*.png` непрозрачные с чёрным фоном; в презентации — тёмная «ботаническая плашка» + `mix-blend-mode: screen` (в v2 плашка нейтрально-серая UIU), серверные ассеты не меняются.
- Действие — `Button`/`ActionButton`, переход — `ArrowLink`/карточка/`Link variant="inline"`; `Link variant="plain"` не используется (перечень в спеке пуст); стрелки `→`/`←` заменяются иконками Phosphor; BottomNav — капсула 64 px + safe-area. Высота/отступы станут токенами/примитивами.

### Проверка
- Скриншоты v2 сняты headless Chromium 159 в `/tmp/opencode/circle-design-direction/` (`styleguide.png`, `home.png`, `home-dark.png`, `home-full.png`); `home-dark.png` — через `home-dark.html`/`?mode=dark`.
- Относительные ссылки в планах/заметках проверены скриптом (все существуют); `git diff --check` чист.
- Код не менялся: `apps/circle`, `docs/ui-spec.md`, `apps/server`, `docs/openapi.json`, `apps/circle/src/infrastructure/generated/openapi.types.ts` не трогали; `bun run typecheck/lint/test/build` в этой сессии не запускались.
- Ревью плана: раунд 1 — «готов с правками» (замечания по границам приёмки, `viewport-fit=cover`, dev-стенду, состояниям компонентов, `noUnusedLocals` внесены); раунд 2 не проведён — субагент упал на лимите API-ключа; после UIU-правок повторное ревью не проводилось — перед выполнением повторить проверку.

### Подводные камни
- В основном checkout `/home/iwwwanow/Projects/iwwwanow_garden` лежит старый untracked `journal/plans/2026-12-24.master.circle-design-polish.md`; актуальные версии планов и журнала — в `master` в `iwwwanow_garden-wt-master` (`8dfcb5f1`), коммиты не запушены. Запускать следующую сессию из `wt-master` или из нового worktree от локального `master`; старый файл в основном checkout не использовать и не перезаписывать вслепую.
- В `apps/circle/.npmrc` нужен `NODE_AUTH_TOKEN` с `read:packages` для `@iwwwanow/eslint-config`; `bun install --frozen-lockfile` без токена падает. `bun run lint` не проверяет `.tsx`, `noUnusedLocals` выключен — неиспользуемые импорты проверять вручную; в `app-root.component.tsx` уже есть неиспользуемый импорт `Outlet`.
- При ручной проверке `dataset.mode="dark"` Telegram-адаптер может удалить атрибут при пустом `backgroundColor`/переключении; выставлять после загрузки, это проверочный приём, а не переключатель темы.
- `mix-blend-mode: screen` для флоральных PNG работает только на тёмной плашке; на светлом фоне изображение выцветает.
- Бюджет запуска истёк 2026-12-25T00:15+03:00, а фиксация итога выполнена позже (сессия приостановлена); новые правки/реализация — только в новом запуске с новым бюджетом.
- UIU не содержит готовой тёмной темы; `owo.css`/`theme/palette.css` — источник цветов; в `owo.css` карточка 190×288 (пропорция близка к заданной владельцем `188/286`).

### Остаток
- Пункт 1 (дизайн-фундамент) не реализован: шаги 2–11 дочернего плана. Нужны ветка/новый worktree от актуального `master`, фиксация утверждённого направления в `docs/ui-spec.md`, токены/примитивы в `presentation/styles/app.css`, `BottomNav` и общие компоненты (страницы — пункт 2), self-host Roboto Condensed в `apps/circle/public/fonts/` + `index.html`, `viewport-fit=cover`, проверки и скриншоты, обновление спеки, отметка пункта 1 мастера.
- Пункт 2 мастер-плана (миграция 11 страниц) — после пункта 1: отдельный `log-work-plan` и отдельный worktree/ветка.
- Для следующей сессии: запускать `$start-plan master resume journal/plans/2026-12-24.master.circle-design-polish.md` из `/home/iwwwanow/Projects/iwwwanow_garden-wt-master` (или из нового worktree от `master`) с новым бюджетом. Сетап worktree для пункта 1:
  1. `git -C /home/iwwwanow/Projects/iwwwanow_garden-wt-master fetch origin` (при необходимости обновить `master`, не теряя локальные docs-коммиты `8dfcb5f1`).
  2. `git -C /home/iwwwanow/Projects/iwwwanow_garden-wt-master worktree add /home/iwwwanow/Projects/iwwwanow_garden-wt-design -b feat/circle-design-foundation master`
  3. Работать в `iwwwanow_garden-wt-design`; основной checkout не трогать. Перед созданием ветки убедиться, что путь/ветка не заняты; `wt-master`, `wt-kumo`, `wt-telegram-sdk` не переиспользовать.
