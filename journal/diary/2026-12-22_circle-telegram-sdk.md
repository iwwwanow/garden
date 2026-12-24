---
status: open
topics: [garden, circle, telegram, sdk]
---
# 2026-12-22 — circle: Telegram Mini App SDK

Продолжение мастер-плана `journal/plans/2026-12-22.master.circle-kumo-telegram-auth.md` (пункт 2). Создан и отревьюирован дочерний план `journal/plans/2026-12-22_circle-telegram-sdk.md` (2 раунда, вердикт «готов с правками», правки и отклонённые замечания внесены), docs-коммит в `master` — `1af62224` (`docs(plan): add circle Telegram SDK child plan`). Работа в ветке `feat/circle-telegram-sdk` от `1af62224` в worktree `/home/iwwwanow/Projects/iwwwanow_garden-wt-telegram-sdk`: `2065c4e2` (`feat(circle): add Telegram Mini App SDK layer`), ветка влита fast-forward в `master` и запушена (`2065c4e2`). Основной checkout `feat/sphere-gpu-lab` с dirty sphere-файлами не трогали; worktree master — `/home/iwwwanow/Projects/iwwwanow_garden-wt-master`.

### Сделано

- Зависимости: точные пины `@telegram-apps/sdk@3.11.8` и `@telegram-apps/sdk-react@3.3.9` в `apps/circle/package.json`, `bun.lock` обновлён в том же коммите; `@telegram-apps/sdk-react` в п.2 не импортируется (React-хуки не нужны до авторизации п.3; решение владельца о паре пакетов оставлено).
- Порт `apps/circle/src/application/ports/telegram-miniapp.port.ts` (`TelegramMiniAppPort`): `initialize()`, `isTelegram()`, `readStartParam()`, `readRawInitData()`, `setBackButtonVisible()`, `onBackButtonClick()`; без внешних импортов, экспорт из барреля портов.
- Адаптер `apps/circle/src/infrastructure/adapters/telegram-miniapp.adapter.ts`: статический импорт `@telegram-apps/sdk`, внедряемые narrow SDK/`window`/`document`; guard DOM, синхронный `isTMA()`, однократная идемпотентная инициализация, каждый шаг в try/catch; `init()` при ошибке помечает failed и не вызывает остальные SDK-методы; `themeParams.mountSync()` + подписка на `isDark`/`backgroundColor`, `documentElement.dataset.mode = "dark"` только при определённом `backgroundColor()` и `isDark() === true` (пустые theme params → light); `miniApp.mountSync()`/`ready()`, `viewport.mount()` fire-and-forget с `.catch` + `viewport.expand()` при доступности; `initData.restore()` в try/catch, raw/startParam читаются по запросу и возвращают `null` при пустых/ошибке; BackButton mount/show/hide/onClick; без `localStorage`, без логов, raw initData не хранится в полях.
- Composition/presentation: `telegram: TelegramMiniAppPort` в `InfrastructureModule`/`PresentationModule`, `AppRoot`/`AppLayout`; `mountApp` синхронно вызывает `telegram.initialize()` до `createRoot(...).render`. Хук `presentation/hooks/use-telegram-back-button.hook.ts` + pure-хелпер `presentation/utils/telegram-back-button.util.ts`: BackButton скрыта на `/`, `/auth`, `/home`, `/leaderboard`, `/profile`, на остальных показана; клик — `navigate(-1)` при `window.history.state.idx > 0`, иначе fallback по таблице (`/seeds`→`/home`, `/seeds/:id`→`/seeds`, `/flower/:id`→`/home`, `/garden/:id`→`/home`, `/herbarium`→`/home`, `/herbarium/:id`→`/herbarium`, `/notifications`→`/profile`); cleanup эффекта скрывает кнопку при размонтировании. Логика авторизации и страницы не менялись.
- Тесты: `telegram-miniapp.adapter.test.ts` (fake SDK/`window`/`document` без DOM-стека: нет Telegram/in-app browser, отсутствие DOM/ошибка `isTMA`, ошибка `init` и однократность, тема/пустые theme params/частичный сбой подписки, rejection `viewport.mount`, пустой/ошибочный `initData`, отсутствие записи в `localStorage` и логов, BackButton+off/no-op, вызовы до init) и `telegram-back-button.util.test.ts`; всего 43 теста в 11 файлах (было 28 в 9).

### Решения

- Тема мапится на Kumo `data-mode="dark"` только при непустом `backgroundColor()`: SDK `themeParams.isDark` возвращает `true` при отсутствии `bg_color`; дефолтные токены Kumo не переопределяются цветами Telegram.
- BackButton инициализируется синхронно до первого рендера; fallback на родительский маршрут используется только при deep-link/отсутствии истории (`history.state.idx` из React Router 8.5.5 проверен).
- По code review отклонено замечание о `viewport.expand()`, зависящем от mount: по SDK `expand` использует `wrapBasic` без `isMounted`-проверки, вызов сразу после init корректен; приняты cleanup BackButton при unmount и откат частичной подписки темы при ошибке `.sub`.

### Проверка

- В чистом worktree: `NODE_AUTH_TOKEN="$(gh auth token)" bun install --frozen-lockfile`; `cd apps/circle && bun run typecheck && bun run lint && bun run test && bun run build` — зелёные (43 теста в 11 файлах; build с предупреждением о чанке >500 kB: JS 726 kB / 231.7 kB gzip).
- Границы: `git diff --name-only $(git merge-base HEAD master) -- apps/server docs/openapi.json apps/circle/src/infrastructure/generated/openapi.types.ts` и `git status --porcelain` по тем же путям пусты; `@telegram-apps/sdk` импортируется только в `telegram-miniapp.adapter.ts`; внешнего скрипта/CDN/`https://telegram.org`/bot token нет (в `index.html` только локальный модульный скрипт).
- Smoke без Telegram: временный Go server `APP_ENV=development PORT=18081 DB_PATH=/tmp/opencode/telegram-smoke.db JWT_SECRET=smoke-secret`, Vite dev `127.0.0.1:15174` (`SERVER_HOST=localhost:18081`), Chromium 159 headless/CDP (`/tmp/opencode/telegram-smoke.mjs`, временный профиль `/tmp/opencode/telegram-smoke-chrome`): `/auth` — 2 инпута, ошибок консоли/HTTP нет, `dataset.mode` отсутствует, `#telegram-custom-styles` нет, localStorage/sessionStorage пусты; `/home` со свежим JWT под `garden_token` — BottomNav есть, ошибок нет, `dataset.mode` отсутствует, localStorage содержит только `garden_token`, sessionStorage пуст. Скриншоты `/tmp/opencode/telegram-smoke-auth.png`, `telegram-smoke-home.png`; временные процессы остановлены, артефакты не коммитились.
- Ручная проверка в реальном Telegram не выполнялась: бота/BotFather ещё нет; CI/релиз и прод-теги не трогали.

### Подводные камни

- SDK `isTMA()` синхронно читает launch params из URL/performance/sessionStorage и требует `window`/`document`: адаптер сначала проверяет guard DOM, затем `isTMA()` в try/catch; вне Telegram init не вызывается.
- SDK сам сохраняет raw launch params (включая `tgWebAppData`) в `sessionStorage` под `tapps/launchParams` и кеширует состояние компонентов в `sessionStorage`; это не `localStorage` и принято в мастер-плане; наш слой не пишет и не логирует initData.
- `themeParams.isDark` без `bg_color` равен `true` — поэтому dark включается только при непустом `backgroundColor()`; подписка корректно откатывается, если второй `.sub` бросит.
- `viewport.expand` доступен независимо от mount (`wrapBasic`), поэтому не ждёт разрешения `viewport.mount()`; `viewport.mount()` fire-and-forget с `.catch` (зависший promise не блокирует рендер).
- В чистом worktree нужны `NODE_AUTH_TOKEN` для GitHub Packages и `bun.lock` в одном коммите с `package.json`; `.tsx` не линкуется ESLint — проверялись `tsc`, сборка, smoke.

### Остаток

- Пункт 3 мастер-плана (новая авторизация: passkey-first, Telegram Mini App initData, Telegram Login OIDC, контракт в backlog-заметке) не начат; перед ним — `log-work-plan`, актуализация `master` и новый изолированный worktree/ветка.
- Бот/BotFather ещё нет: ручная проверка SDK в реальном Telegram (тема, viewport, BackButton, startapp) откладывается; серверный трек (валидация initData, passkey/Telegram-эндпоинты) — отдельно.
- Ветка `feat/circle-telegram-sdk` влита в `master` и запушена; worktree `/home/iwwwanow/Projects/iwwwanow_garden-wt-telegram-sdk` и `wt-master`/`wt-kumo` пока оставлены (можно удалить feature-worktree/ветку после проверки).
