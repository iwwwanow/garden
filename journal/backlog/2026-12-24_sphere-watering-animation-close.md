---
status: done
topics: [cpp, raylib, game, sphere, animation, blender, gltf]
---
# 2026-12-24 — Итог пункта 12: анимация полива гнома (CastShort_MDwarf → cast)

Пункт 12 мастер-плана `journal/plans/2026-12-20.master.sphere-raylib-game.md` выполнен по плану `journal/plans/2026-12-24_sphere-watering-animation.md` в запуске `journal/runs/2026-12-24_sphere-stabilize-and-animation.md` (пункт 8 закрыт ранее коммитом `20926e72`). `apps/client.sphere/scripts/blender/export_character_glb.py` получил опциональный `--cast`, а `gnome.glb` переэкспортирован с клипом `cast` (`CastShort_MDwarf`, 61 keyframe/1.0 с, 668 380 байт, SHA256 `2b3fb07c2308b405c0d4bdca634f1fc4c63cb7998ff803c157214d0ada60b545`); геометрия (6 мешей) сохранена.

В `WorldState` добавлен счётчик `water_actions` (инкремент только при успешном `WaterFlower`), а `CharacterModel` проигрывает одноразовый `cast` по событию полива в 60 fps и возвращается к `idle`/`run`; при отсутствии клипа модель грузится без него, `src/game/` остаётся без raylib. Проверено: `make -C apps/client.sphere native web` зелёный, `sphere_web.data` — 711 760 байт; native — новый GLB (`cast=61`) и fallback на старом GLB (`cast=0`); web smoke в headless Chromium — жест и возврат в idle на скриншотах, цветок светлеет, негативные клики без `cast`, повторный полив перезапускает `cast`, ошибок приложения нет. Подробности, ограничения и замечания ревью — `journal/diary/2026-12-24_sphere-watering-animation.md`.

Точка продолжения: пункты 9–11 мастер-плана; выбор UI-платформы отложен (`journal/backlog/2026-12-24_sphere-ui-platform.md`). Push не выполнялся; локальный коммит пункта 12 — без push. Закрытая бэклог-заметка пункта 12: `journal/backlog/2026-12-23_sphere-watering-animation.md` (`status: done`, ссылается на эту заметку).
