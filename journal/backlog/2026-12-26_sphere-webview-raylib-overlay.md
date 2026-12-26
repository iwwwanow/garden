---
status: done
topics: [sphere, webview, raylib, ui, saucer]
---
# 2026-12-26 — WebView-обёртки не стыкуются с raylib поверх OpenGL

WebView-обёртки (`webview/webview`, Saucer, Tauri) используют системный WebView (WebView2, WKWebView, WebKitGTK) и обычно дают отдельное окно, поэтому прозрачный оверлей поверх OpenGL-окна raylib неудобен и не кроссплатформен — GTK4 WebKitGTK не встраивается в GLFW-окно, поведение зависит от ОС. Для Sphere проблема не в самом Saucer, а в стыковке с raylib: raylib рисует в собственное OpenGL/GLFW-окно, WebView создаёт своё окно/виджет, два окна не подходят, а встроить WebView поверх GL-поверхности raylib кроссплатформенно не получается. Этот путь имеет смысл, только если весь клиент — web-приложение (фронтенд React/Kumo/Tailwind, 3D внутри WebView через WebGL/WebGPU, raylib в WASM) и native-сборка превращается в web-оболочку; для текущей архитектуры «нативный raylib-клиент + in-engine UI (RmlUi)» он не подходит. См. `journal/backlog/2026-12-24_sphere-ui-platform.md` (пункт 6 альтернатив) и `journal/backlog/2026-12-26_saucer-webview-library.md`.
