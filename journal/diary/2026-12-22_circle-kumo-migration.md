---
status: open
topics: [garden, circle, kumo, telegram, auth, ui]
---
# 2026-12-22 — circle: переезд presentation на Kumo defaults

Продолжение мастер-плана `journal/plans/2026-12-22.master.circle-kumo-telegram-auth.md`: получены ответы владельца на открытые вопросы, правила изолированного worktree и актуализации `master` внесены в план, создан и выполнен дочерний план пункта 1 `journal/plans/2026-12-22_circle-kumo-migration.md` (status: done, ревью 2 раунда, вердикт «готов»). Docs-коммит в `master`: `9c21d733` (`docs(plan): record circle decisions and add Kumo migration plan`). Работа в ветке `feat/circle-kumo` от `9c21d733` в worktree `/home/iwwwanow/Projects/iwwwanow_garden-wt-kumo`: `33d457c9` — код, `64086069` — ui-spec, `13520836` — закрытие плана. Ветка влита fast-forward в `master` (`13520836`), затем `081f1809` — отметка пункта 1 в мастер-плане; ветка и `master` запушены. Основной checkout `/home/iwwwanow/Projects/iwwwanow_garden` на `feat/sphere-gpu-lab` с dirty sphere/journal-файлами не трогали. Worktree master — `/home/iwwwanow/Projects/iwwwanow_garden-wt-master`.

### Сделано

- Ответы владельца (2026-12-22) внесены в мастер-план: токены — переход на дефолты Kumo с обновлением `docs/ui-spec.md`; модель авторизации — passkey-first в web + Telegram Mini App `initData` + привязка аккаунтов + Telegram Login (OIDC/ID token) в обычном браузере; новый пользователь в TMA может создать аккаунт по валидному `initData` с привязкой `telegram_id` (username из Telegram username с фолбэком/правкой позже); пароль — fallback для существующих пользователей на переходный период, обратная совместимость до релиза не требуется; SDK — `@telegram-apps/sdk@3.11.8` + `@telegram-apps/sdk-react@3.3.9`, `@twa-dev/sdk` отклонён; бота/BotFather ещё нет. В мастер-план добавлено правило: работа только в изолированном worktree, перед каждой новой веткой актуализировать `master` (`git fetch origin` + fast-forward/merge в worktree `master`). Обновлены `journal/planning.md` и `journal/backlog/2026-12-21_circle-deferred-items.md`.
- Пункт 1 (Kumo): `apps/circle/src/infrastructure/presentation/styles/app.css` сокращён с 529 строк до ~22: сохранены `@source` и порядок импортов Kumo до Tailwind, в `@theme` только `--font-sans: "Inter"`, удалены переопределения `--color-kumo-*`/`--radius-*`/`:root --garden-*` и `* { border-radius: 0 !important }`, фон/текст body — токены Kumo (`--color-kumo-canvas`, `--text-color-kumo-default`), `#app { isolation: isolate; }`.
- Переведены 6 общих компонентов (`ActionButton` → Kumo `Button`, `BottomNav`, `FlowerCard` → `LayerCard`+`Badge`, `HeroBanner`, `UserRow`, `DevPanel` → Kumo `Button`/`Input` + native select на токенах) и все 11 страниц (`auth`, `home`, `garden`, `seeds`, `seed-detail`, `flower-detail`, `herbarium`, `herbarium-detail`, `leaderboard`, `profile`, `notifications`) на granular Kumo components (`Button`, `Input`, `Tabs`, `Select`, `Badge`, `LayerCard`, `Empty`, `Text`, `Loader`, `Link`) и Tailwind-токены; inline-стили и старые flat-hex/`--garden-*` в presentation удалены. `Link` импортируется granular и используется с `render={<RouterLink to=... />}` (`LinkProvider` в granular-экспорте отсутствует). `ActionButton`: `primary`/`confirm` → Kumo `primary` (у Kumo нет success-варианта кнопки), `muted` → `secondary`, `size="lg"`, `w-full max-w-[363px]`, `loading` — проп Kumo. `Select` в `seeds-page` передан `items` с label и `className="w-full"`.
- `docs/ui-spec.md` обновлён: Design System на Kumo defaults (токены/радиусы/типографика/компоненты, Inter, `isolation: isolate`), компоненты описаны через Kumo, SSR-пометки заменены на CSR SPA, устаревший открытый вопрос по herbarium visibility API убран; `journal/planning.md:54` переведён на дефолты Kumo; дочерний план закрыт (`status: done`, все пункты `[x]`); в мастер-плане пункт 1 отмечен `[x]`.
- Новых зависимостей нет, версия `@cloudflare/kumo` осталась 2.22.0, `package.json`/`bun.lock` не менялись. `apps/server`, `docs/openapi.json`, `apps/circle/src/infrastructure/generated/openapi.types.ts` не изменены.

### Решения

- Kumo defaults и обновление `docs/ui-spec.md` вместо сохранения flat-токенов ui-spec (решение владельца).
- `ActionButton confirm` мапится на Kumo `primary`: у Kumo `Button` нет success-варианта, а подмена фона не работает из-за внутреннего градиентного span с inline CSS-переменными `--kumo-button-emphasis-*`; семантическое имя `confirm` оставлено в API/документации.
- Иконки/ASCII-плейсхолдеры в этом пункте не заменялись на Phosphor — вопрос выбора иконок остаётся открытым в ui-spec.
- Visual-проверка выполнена локальным dev-стеком (Go `APP_ENV=development` на временной SQLite + Vite dev), без изменения сервера/данных репозитория.

### Проверка

- В чистом worktree (после удаления `node_modules`/`dist`): `NODE_AUTH_TOKEN="$(gh auth token)" bun install --frozen-lockfile`; `cd apps/circle && bun run typecheck && bun run lint && bun run test && bun run build` — зелёные (28 тестов в 9 файлах; build с прежним предупреждением о чанке >500 kB).
- Границы: `git diff --name-only $(git merge-base HEAD master) -- apps/server docs/openapi.json apps/circle/src/infrastructure/generated/openapi.types.ts` и `git status --porcelain` по тем же путям пусты; старые `--garden-*`/flat-hex/`style={{}}` в presentation отсутствуют; в собранном CSS есть `--color-kumo-canvas`, `text-kumo-default`, `isolation:isolate`, `rounded-lg`, нет `--garden-*`/старых hex/глобального `*{border-radius:0!important}`.
- Визуальный чеклист: локальный Go server `APP_ENV=development PORT=18080 DB_PATH=/tmp/opencode/garden-kumo.db JWT_SECRET=... go run ./cmd/server`, Vite dev `/home/iwwwanow/Projects/iwwwanow_garden-wt-kumo/apps/circle` на `127.0.0.1:15173` с `SERVER_HOST=localhost:18080`; seed через API (`/api/auth/register|login`, `/api/flowers/plant`, `/api/flowers/1/water` от bob, `/api/flowers/1/request-watering`, `/api/dev/seeds`, `/api/dev/tick`) — alice с живым цветком/семенами/уведомлением, bob с высохшим цветком в гербарии. Chromium 159 headless через CDP (`/tmp/opencode/visual-check.mjs`): 13 снимков в `/tmp/opencode/kumo-visual/` — `/auth` login и register, `/home`, `/garden/2`, `/seeds`, `/seeds/1`, `/flower/1`, `/leaderboard`, `/profile`, `/notifications`, `/herbarium`, `/herbarium/2`, открытый DevPanel; ошибок консоли/HTTP нет, горизонтального переполнения на 402px нет. Временные скрипты/скриншоты/БД не коммитились.
- CI/релиз после push в master и прод-деплой в этой сессии не проверялись; прод-теги не трогали.

### Подводные камни

- `@source` сканирует весь `dist` Kumo, поэтому в собранном CSS присутствуют собственные утилиты Kumo вроде `!rounded-none` (`border-radius:0!important`); это не глобальный сброс — проверять отсутствие `*{border-radius:0!important}`/старых overrides, а не буквальную подстроку.
- Kumo `Select` без `items` показывает сырое значение (`1`) и имеет `w-max`; нужны `items` с `label` и `className="w-full"`.
- Действия Hero уходили под фиксированный BottomNav 101px; исправлено `pb-[130px]` у HeroBanner и `px-5`/`max-w-[363px]` у кнопок; DevPanel в dev — плавающий оверлей (закрытая полоска может перекрывать контент, это dev-only).
- `/api/dev/tick` не сдвигает часы, а обрабатывает текущий день и сушит неполитые цветы; повторный вызов в тот же день — no-op; лимит посадки 1 цветок/пользователь/день; `/api/dev/seeds` требует `flower_id`. В seed bob полил цветок alice до тика, поэтому alice остался живым, bob высох.
- DevPanel включается через Vite `import.meta.env.DEV`; для защищённых маршрутов в Chromium headless JWT кладётся в `localStorage` под ключом `garden_token` через CDP. `bun run lint` проверяет только `.ts`; `.tsx` ловятся `tsc`/сборкой/визуальным чеклистом.
- Ревью плана: 2 раунда; раунд 2 подтвердил отсутствие блокеров (ревьюер упёрся в лимит шагов до финального отчёта, итог и принятые правки зафиксированы в `## Ревью 2026-12-22` плана).

### Остаток

- Пункты 2 (Telegram SDK) и 3 (новая авторизация) мастер-плана открыты; перед каждым — отдельный вызов `log-work-plan`, актуализация `master` и новый изолированный worktree/ветка.
- Бота/BotFather ещё нет; ручная проверка в Telegram откладывается; серверный трек (passkeys/Telegram-валидация, контракт в `journal/backlog/`) — отдельно.
- Ветка `feat/circle-kumo` влита в `master` и запушена; worktree `/home/iwwwanow/Projects/iwwwanow_garden-wt-kumo` и worktree master `/home/iwwwanow/Projects/iwwwanow_garden-wt-master` пока оставлены (можно удалить feature-worktree/ветку после проверки). Скриншоты/скрипты визуальной проверки — в `/tmp/opencode/`, не в репозитории.
