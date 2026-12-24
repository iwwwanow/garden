---
status: done
topics: [garden, sphere, cpp, raylib, animation]
---
# 2026-12-23 — Анимация полива гнома в sphere

Решение владельца 2026-12-23 — вынести анимацию полива в отдельную задачу, не делать в пункте 5 мастер-плана. В `dwarf.m.m000.blend` нет отдельной анимации полива; среди 89 actions ближайший кандидат — короткий жест рукой `CastShort_MDwarf` (кадры 0–24), его пригодность нужно проверить визуально; в `apps/client.sphere/assets/models/gnome.glb` он не экспортирован (сейчас там только клипы `idle`/`run`). Для задачи нужно: переэкспортировать `gnome.glb` с третьим клипом (`CastShort_MDwarf` → например `cast`), научить `CharacterModel` воспроизводить его по событию полива (не сбивая `idle`/`run`), проверить визуально тайминг/поворот и что это не ломает WASM-preload и `CharacterModel` без клипа. Ссылки: мастер-план `journal/plans/2026-12-20.master.sphere-raylib-game.md` (пункт 12), план пункта 5 `journal/plans/2026-12-23_sphere-flowers-watering.md`.

Закрыто пунктом 12: план `journal/plans/2026-12-24_sphere-watering-animation.md`, дневник `journal/diary/2026-12-24_sphere-watering-animation.md`, итог `journal/backlog/2026-12-24_sphere-watering-animation-close.md`.
