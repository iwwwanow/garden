---
status: done
topics: [garden, circle, ui, design, kumo, uiu]
---
# 2026-12-25 — circle: направление v2 утверждено, Roboto Condensed self-host

Владелец 2026-12-25 утвердил направление v2 «Ботанический сад» на палитре UIU (синий акцент + светло-серые, статусные цвета только по необходимости), Roboto Condensed, пропорция карточек 188/286, тёмная производная UIU — формулировка владельца: «макет утверждаю. отлично выглядит». Решение по Q2: Roboto Condensed — self-host в `apps/circle/public/fonts/` (не Google Fonts), через `apps/circle/index.html` и статические файлы шрифта; тёмная схема в браузере включается по утверждённому макету v2, Telegram-dark проверяется отдельно. Это закрывает Q1/Q2 активного плана `../plans/2026-12-24_circle-design-foundation.md` (мастер `../plans/2026-12-24.master.circle-design-polish.md`, обратная связь `2026-12-25_circle-design-direction-uiu.md`, вариант A `2026-12-25_circle-design-flow-a.md`, запуск `../runs/2026-12-24_circle-design-polish.md`). Код `apps/circle` и `docs/ui-spec.md` пока не менялись; следующий шаг — новый запуск с отдельным бюджетом: шаг 2 плана (ветка/worktree, фиксация направления в `docs/ui-spec.md`), затем шаги 3–11.
