---
status: done
topics: [garden, circle, bug, frontend]
---
# 2026-12-22 — circle: TypeError: e is not iterable на /home при пустом списке цветов

Закрыто 2026-12-22 в `v1.1.0`: сервер инициализирует срезы и отдаёт `[]` для пустых списков, клиент валидирует запросы/ответы zod-схемами в `FetchHttpAdapter` (битый ответ даёт контролируемую ошибку `ApiValidationError` вместо белого экрана). Добавлены repository/HTTP-тесты пустых списков и клиентские тесты пустого `/home`. Подробности — `journal/diary/2026-12-22_garden-openapi-phases2-5.md`.

В браузере на проде `https://circle.garden.iwwwanow.ru/home` белый экран, в консоли `Uncaught TypeError: e is not iterable` в `GardenMapper.split` (бандл `index-CLoR4dWS.js`, функция `u=class{static split(e){... for(let i of e) ...}}`). Причина: сервер для пустого списка отдаёт JSON `null` вместо `[]` (Go nil-срез; напр. `ListByUserID` в `internal/infrastructure/repositories/user-flower.repository.go` и поля в `/api/me`, `/api/flowers/user/:id`), а клиент передаёт значение в `GardenMapper.split(flowers)` без нормализации (`home-page.component.tsx`, `garden-page.component.tsx`, `get-herbarium.use-case.ts`). Исправление (не сделано, владелец вернётся позже): сервер должен отдавать `[]` для пустых списков (инициализировать срезы) и/или клиент нормализует `flowers ?? []`; добавить тесты на пустой ответ. Подробности — `journal/diary/2026-12-22_circle-current-state.md`.
