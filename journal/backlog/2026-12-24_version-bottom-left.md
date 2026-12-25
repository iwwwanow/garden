---
status: open
topics: [sphere, ui, version]
---
# 2026-12-24 — Отрисовка текущей версии в левом нижнем углу

Идея владельца — добавить отрисовку текущей версии в левый нижний угол по аналогии с xtc-toaster, где компонент `VersionPanel` в `Panel position="bottom-left"` показывает `v<version>` или `dev`, а значение приходит из `APP_VERSION` сборки. В garden `APP_VERSION` уже есть в circle (`config.appVersion`, по умолчанию `dev`), но показывается только на странице профиля; в sphere отрисовки версии нет, а версионирование и публикация sphere ещё не настроены — подробнее `journal/backlog/2026-12-24_sphere-native-cicd-installers.md`. Вероятная цель — sphere (raylib-оверлей), но это не согласовано; UI-платформа sphere выбрана — RmlUi (решение 2026-12-24, `journal/backlog/2026-12-24_sphere-ui-platform.md`). Решений по отображению версии не принято, ничего не согласовано.
