---
status: open
topics: [sphere, saucer, webview, cpp, ui]
---
# 2026-12-26 — Saucer: C++ WebView-библиотека на заметку

Saucer — кроссплатформенная C++23 библиотека WebView (MIT, актуальная версия 8.0.5); бинарник может быть ~250 КБ, потому что используется системный WebView: Windows — Win32 + WebView2 (также есть Qt + QWebEngine), Linux — GTK4 + WebKitGTK, macOS — Cocoa + WKWebView. Возможности: interop C++ ↔ JavaScript через рефлексию (`expose` / `evaluate`), C++20-корутины, потокобезопасность, кастомные схемы, встраивание frontend в бинарник, frameless/прозрачные окна, доступ к нативным платформенным ручкам. Saucer — интересный инструмент, который стоит иметь в виду, если Sphere или другой клиент станет целиком web-приложением (React + Kumo + Tailwind, как в circle) в нативной обёртке; для текущей архитектуры «нативный raylib-клиент + in-engine UI» он не подходит из-за стыковки с raylib (см. `journal/backlog/2026-12-26_sphere-webview-raylib-overlay.md` и `journal/backlog/2026-12-24_sphere-ui-platform.md`). Это идея на заметку, не решение; не согласовано.

Источники: https://saucer.github.io/ и https://github.com/saucer/saucer
