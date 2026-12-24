---
status: done
mode: force
topics: [cpp, raylib, game, sphere, wasm, build, animation]
started_at: 2026-12-24T19:04:00+03:00
deadline: 2026-12-24T21:00:00+03:00
finished_at: 2026-12-24T19:35:00+03:00
---
# 2026-12-24 — запуск: стабилизация сборки и анимация полива Sphere (пункты 8 и 12)

Мастер-план: journal/plans/2026-12-20.master.sphere-raylib-game.md
Активные планы: journal/plans/2026-12-24_sphere-build-stabilization.md (пункт 8), journal/plans/2026-12-24_sphere-watering-animation.md (пункт 12)

## Согласования владельца (2026-12-24)

- Объём: пункты 8 и 12 мастер-плана (стабилизация сборки и закрепление версий; анимация полива гнома `CastShort_MDwarf`). Пункты 9, 10, 11 не входят.
- Режим: `force`; решения в пределах объёма принимаются агентом с фиксацией причин, альтернатив, рисков и способа проверки/отката.
- Время: оптимистично ~65–80 мин на оба пункта, ожидаемо ~100–110 мин; предельный дедлайн 2026-12-24T21:00:00+03:00 (Europe/Moscow).
- Журнал: запись запуска, дочерние планы, решения, итоговая заметка, дневник и обновление чекбоксов/мастера разрешены.
- Код и конфиги сборки: разрешены в границах пунктов 8 и 12 (apps/client.sphere, корневые Makefile/.gitignore, скрипты/ассеты).
- Локальные сборки и проверки в изоляции: разрешены; установка пакетов не согласована.
- Создание инструментов исследования: запрещено; используются существующие скрипты.
- Подготовка стенда: разрешён локальный HTTP-сервер для smoke WASM; внешние хосты запрещены.
- Нагрузка/бенчмарки: разрешены, но для этих пунктов не требуются.
- Локальные коммиты без push: разрешены. Push, PR, инфраструктура и прод без отдельного согласия запрещены.
- Вопрос владельца по UI (React/Kumo в C++): зафиксирован как вход для плана пункта 10; на пункты 8 и 12 не влияет.

## Состояние на старте

- Репозиторий: `/home/iwwwanow/Projects/iwwwanow_garden`, ветка `feat/sphere-gpu-lab`, HEAD `f73e24f9525a696c44128855ffa3589a0747cc00`, рабочее дерево чистое.
- Другие репозитории: `~/Projects/iwwwanow_garden_local` (исходные blend и скрипты подготовки, только чтение).
- Worktree `iwwwanow_garden-wt-kumo`, `-wt-master`, `-wt-telegram-sdk` чистые; активных запусков и процессов `sphere_native`/сборки нет.
- Точка продолжения прошлого запуска (`journal/runs/2026-12-24_sphere-world-collisions-2.md`): пункт 8 — детализировать через `log-work-plan`.

## Прогресс

- 19:04 — старт запуска, согласованы объём (пункты 8 и 12), дедлайн 21:00 MSK и границы; создана запись запуска.
- 19:06 — собраны факты по сборке и анимации; созданы дочерние планы 8 и 12, добавлены ссылки в мастер.
- 19:10–19:16 — раунд 1 ревью `plan-reviewer` по обоим планам: план 8 (чистота дерева, защита от системного raylib, порядок целей/clean, Emscripten PATH, раскладка кэша, старый кэш, fallback-правило) и план 12 (60 fps сэмплирование raylib, `keyframeCount` cast ~61/1 с, останов на целом кадре, baseline 6 мешей/Icosphere helper, проверка fallback старым GLB, inline CDP, логи, `!=` счётчика, закрытие бэклога) — замечания проверены и влиты в планы; запущен раунд 2 ревью.
- 19:18 — раунд 2 ревью завершён по обоим планам; приняты правки про чистку `build-*` и флаги native raylib, точные пути коммита, headless sway/Xwayland вместо рабочего `DISPLAY=:0`, сервер на `127.0.0.1`, логи в stdout, бэкап нового GLB при fallback-проверке, фактический `keyframeCount`, закрытие записи запуска в коммите пункта 12; оба плана готовы, начинаю пункт 8.
- 19:19 — пункт 8: создан `scripts/build-raylib.sh`, заменён `build-raylib-web.sh`, обновлены пресеты/CMake-Lists/Makefile/.gitignore/README/CLAUDE.md; кэш raylib перенесён в `.cache/raylib-6.2/`.
- 19:21 — собраны pinned raylib native/web (`native-raylib`, `web-raylib`), затем чистая пересборка `make clean native-raylib native web-raylib web` — зелёная; `raylib_DIR` в обоих кэшах указывает на `.cache/raylib-6.2/prefix-*`; `rg raylib|rlgl src/game` пуст.
- 19:24 — smoke: web в headless Chromium (WebGL2) рисует сцену, приложение без ошибок (404 только favicon, SwiftShader warnings); native в headless sway + Xwayland (:99) с `timeout 6` — код 124, модели загружены, ошибок нет.
- 19:25 — по просьбе владельца создана backlog-заметка `journal/backlog/2026-12-24_sphere-ui-platform.md` (выбор UI-платформы отложен, перечень инструментов сохранён), ссылка добавлена в конец мастер-плана; готовятся дневник и итоговая заметка пункта 8.
- 19:27 — пункт 8: созданы дневник `journal/diary/2026-12-24_sphere-build-stabilization.md` и итоговая заметка `journal/backlog/2026-12-24_sphere-build-stabilization.md`, план пункта отмечен `done`, пункт 8 мастера отмечен `[x]`; локальный коммит `20926e72` (запись запуска остаётся `running` до завершения пункта 12).
- 19:28–19:31 — пункт 12: `export_character_glb.py` получил опциональный `--cast`, `gnome.glb` переэкспортирован (668 380 байт, SHA256 `2b3fb07c2308b405c0d4bdca634f1fc4c63cb7998ff803c157214d0ada60b545`: 6 мешей как в старом, POSITION-границы совпадают, клипы `idle` 0.625 с, `run` 0.4167 с, `cast` 1.0 с/61 keyframe); добавлены `water_actions` в `WorldState` и state machine `cast` в `CharacterModel` (stdout-логи); `make -C apps/client.sphere native web` зелёный, `sphere_web.data` 711 760 байт (668 380 + 43 380).
- 19:32 — пункт 12 проверки: fallback на старом GLB (native headless с новым Xwayland на запуск) — `loaded clips: idle=38 run=26 cast=0`, warning «cast clip not found», без ошибок; новый GLB — `cast=61`, загрузка ок. Web smoke в headless Chromium: клик по неполитому цветку → `[model] cast start action=1` / `cast end`, цветок стал светлым, по скриншотам видно жест и возврат в idle; клики по политому/мёртвому/мимо — без `cast` (1→1); два успешных полива подряд во время жеста — `action=2`, `action=3` и один `cast end`; ошибок приложения нет (только favicon 404 и SwiftShader warnings). Запущен `code-reviewer` по diff пункта 12.
- 19:34 — `code-reviewer`: серьёзных замечаний нет; известное ограничение сброса счётчика и косметические мелочи записаны в дневник. Созданы дневник `journal/diary/2026-12-24_sphere-watering-animation.md` и итоговая заметка `journal/backlog/2026-12-24_sphere-watering-animation-close.md`, план пункта 12 переведён в `done`, пункт 12 мастера отмечен `[x]`; локальный коммит пункта 12 без push, запись запуска закрыта.

## Итог

- Результат: пункты 8 и 12 мастер-плана закрыты. Итоговые заметки: `journal/backlog/2026-12-24_sphere-build-stabilization.md`, `journal/backlog/2026-12-24_sphere-watering-animation-close.md`; дневники: `journal/diary/2026-12-24_sphere-build-stabilization.md`, `journal/diary/2026-12-24_sphere-watering-animation.md`.
- Причина остановки: согласованный объём выполнен; бюджет не исчерпан (затрачено ~31 мин из ~116 мин до дедлайна). Push не выполнялся.
- Точка продолжения: пункты 9–11 мастер-плана `journal/plans/2026-12-20.master.sphere-raylib-game.md`; выбор UI-платформы отложен владельцем — `journal/backlog/2026-12-24_sphere-ui-platform.md` (решение позже, перед детализацией пунктов 10–11).
