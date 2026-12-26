---
status: open
topics: [sphere, cpp, raylib, cicd, packaging, release]
---
# 2026-12-24 — Sphere: CI/CD native-сборок, установщики и публикация релизов

Владельцем 2026-12-24 в конец мастер-плана Sphere добавлен пункт 13: CI/CD native-сборок под Linux, Windows и macOS, установщики для этих платформ, публикация ресурсов/релизов на GitHub, возможно пакет в yay (AUR) и попутное тестирование `.exe`. Ничего ещё не реализовано и не согласовано: инструменты CI и упаковки, форматы установщиков, подпись, версионирование и состав публикуемых артефактов выбираются в отдельном `log-work-plan`. Ресурсы (включая L2-модели) публикуются в GitHub по решению владельца. Мастер-план: `journal/plans/2026-12-20.master.sphere-raylib-game.md`, пункт 13. Закреплённая сборка: raylib 6.2 из исходников (`.cache/raylib-6.2`, скрипт `apps/client.sphere/scripts/build-raylib.sh`), native `sphere_native`, web `sphere_web` (Emscripten 7.0.5-1); см. `journal/diary/2026-12-24_sphere-build-stabilization.md`. Отдельная связанная CI-задача: `journal/backlog/2026-12-23_sphere-openapi-cpp-ci.md` (OpenAPI-типы и проверка контракта в CI). 2026-12-25 решением владельца пункт 13 перенесён из мастер-плана в бэклог (приоритет — серверный трек: серверные функции, мультиплеер, WebSocket); мастер-план закрыт по пунктам 1–12, запуск: `journal/runs/2026-12-25_server-multiplayer-planning.md`.
