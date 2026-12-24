---
status: open
topics: [sphere, ui, cpp, raylib, wasm, html, css]
---
# 2026-12-24 — Выбор UI-платформы sphere: HTML/CSS, консистентность с circle и пользовательские интерфейсы

Владелец 2026-12-24 согласился: для пункта 10 мастер-плана (контекстное меню по ЛКМ) UI-платформу не менять — меню проще сделать raylib-оверлеем; выбор UI-платформы зафиксировать отдельным решением перед пунктами 10/11, не менять стек посреди пунктов 8/12. Решение владелец примет позже («приму решение позже, сделаю выбор позже»). Цель — удержать консистентность интерфейса между circle и sphere (в circle — React 19 + @cloudflare/kumo 2.22.0 + Tailwind v4, Vite SPA, Bun; см. план `journal/plans/2026-12-20_garden-web-server-deploy.md`), но нужен универсальный инструмент построения интерфейсов, понятный конечному пользователю (HTML+CSS удобно; самописные костыли не подходят), с возможностью пользователям строить свои кастомные интерфейсы. Открыт вопрос, можно ли отрисовывать HTML/CSS в C++ (native raylib) и WASM.

Если нужна настоящая консистентность с circle и пользовательские HTML/CSS-интерфейсы, целевой стек: web-UI (React/Kumo/Tailwind) + прослойка команд/состояния к игре; в WASM UI в DOM поверх canvas (стандартно, легко, пользовательские темы/плагины в sandbox/iframe); в native полноценный React/Kumo без CEF/Ultralight/Gameface не запустить — варианты CEF (полный стек, тяжёлый), Ultralight/Gameface (проприетарно) или native-клиент как webview-оболочка вокруг той же web-сборки. Если важнее native in-engine UI — RmlUi (лёгкий HTML/CSS-подобный) или litehtml (ещё легче, без JS), но это подмножество и без React/Kumo. Точные условия лицензий проверить перед выбором.

## Инструменты

Условия лицензий проверить перед выбором.

1. DOM-overlay в WASM: штатный DOM браузера поверх canvas raylib; React 19 + Kumo + Tailwind v4 как в circle или чистые HTML/CSS/JS; только sphere_web; ноль зависимостей, DevTools, sandbox/iframe для пользовательских тем; native не работает.
2. CEF (Chromium Embedded Framework, BSD-лицензия): полный HTML/CSS/JS, Linux/macOS/Windows native, те же React/Kumo/Tailwind; тяжёлый (сотни МБ, отдельные процессы), нужен offscreen-рендер в текстуру/окно и проброс ввода.
3. Ultralight: лёгкий HTML/CSS/JS-движок для игр, offscreen-рендер, native (Windows/Linux/macOS); проприетарный, условия лицензии зависят от использования; нет WASM.
4. Sciter: HTML/CSS + TIScript/JS, встраивается в C++; native; компактный; проприетарный, свой скриптовый движок, не React/DOM; нет WASM; окно/оверлей интегрируется отдельно.
5. Gameface (Coherent): коммерческий HTML/CSS/JS UI-мидлвар для игр, native/консоли; полный web-стек; дорого/проприетарно, избыточно для личного проекта; нет браузерного WASM.
6. WebView-обёртки (`webview/webview`, Saucer, Tauri): системный WebView (WebKitGTK / WebView2 / WKWebView), standard HTML/CSS; native; обычно отдельное окно, прозрачный оверлей поверх OpenGL неудобен, поведение зависит от ОС; подходит, если весь клиент — web-приложение в обёртке.
7. RmlUi: C++ HTML/CSS-подобная библиотека игрового UI (RML + CSS-подмножество), renderer-agnostic, OpenGL-бэкенды, скриптовые плагины; открытая (MIT); лёгкая, интегрируется с raylib через рендер-интерфейс; native (WASM теоретически возможно, но не основной таргет); это не стандартный HTML/DOM, CSS неполный, React/Kumo не запустятся.
8. litehtml: лёгкий C++ HTML/CSS-рендерер, парсит HTML/CSS и отдаёт команды отрисовки; open source; native, потенциально WASM; без JS/DOM, CSS ограничен, нужен свой рендер-бэкенд.
9. raygui: простые immediate-mode контролы для raylib; native/WASM; не HTML/CSS.
10. Dear ImGui: immediate-mode C++ UI; native/WASM; быстро для отладки/редакторов, не HTML/CSS/DOM.
11. LVGL: встраиваемый GUI с CSS-подобными стилями; native/WASM/embedded; не HTML/CSS/JS.
12. Не рекомендуется как «универсальный HTML-UI»: Yoga/Taffy + свой painter и самописные CSS-парсеры/лейауты (костыли); Qt WebEngine (фактически Chromium, тяжёлый, GPL/commercial, не про raylib-игру); Electron/Tauri как единственный UI (меняет архитектуру клиента на web-shell).

## Ссылки

Мастер-план `journal/plans/2026-12-20.master.sphere-raylib-game.md` (пункты 10–11), активный запуск `journal/runs/2026-12-24_sphere-stabilize-and-animation.md`, текущие планы пунктов 8 и 12 `journal/plans/2026-12-24_sphere-build-stabilization.md`, `journal/plans/2026-12-24_sphere-watering-animation.md`.
