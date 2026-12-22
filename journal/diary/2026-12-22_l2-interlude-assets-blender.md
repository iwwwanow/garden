---
status: done
topics: [lineage2, interlude, blender, assets, modding]
---
# 2026-12-22 — Lineage 2 Interlude: экспорт ассетов в Blender

Исследование клиента Lineage 2 Interlude и пайплайна экспорта оригинальных моделей/анимаций в Blender для готовых `.blend`. Всё вне git в `~/Projects/iwwwanow_garden_local`: клиент `interlude/` (Interlude_Client.zip распакован, ~9.1G), экспорт `out/`, скрипт `scripts/prepare_blender.py`, готовые сцены `out/blend/`. Рабочая директория сессии — `~/Projects/iwwwanow_garden`.

### Сделано
- Пересмотр решения: в предыдущей записи мастер-плана (2026-12-21 sphere) зафиксировано «Ассеты Lineage 2 не извлекаем и не используем (лицензионный риск)». Пользователь 2026-12-22 явно пересмотрел подход: хочет использовать оригинальный рукотворный продукт L2, дать игре вторую жизнь, и предпочитает ручную работу ИИ-генерации вторички. Практическая договорённость в беседе: сырые файлы клиента отдельно не распространять, указывать происхождение, не продавать доступ.
- Изучен платный L2 Editor Pro (l2crypt.com): Windows-редактор ассетов L2 (UE2), Basic €9.99, Animations €49, VertMeshes €49, Effects €99, Clients €49, Repair €19, Full €250; прямой интеграции с Blender нет, round-trip через PSK/PSA. Пользователь решил платный софт не использовать; выбран бесплатный пайплайн.
- Форматы: скелетные меши и анимации `.ukx`, статические `.usx`, текстуры `.utx` (DDS/DXT), данные `.dat/.int/.ini`; обменные `.psk/.psa`, `.3d`.
- Бесплатные инструменты: UModel/UE Viewer (AUR `umodel`, установлен `/usr/bin/umodel`, Linux CLI без GUI), Blender 5.3.1 + расширение `bl_ext.blender_org.io_scene_psk_psa` (уже установлено), L2EncDec при необходимости. Клиент Interlude скачан пользователем и распакован.
- UModel: у установленной сборки нет флага `-all` (`invalid option: -all`); экспорт `umodel -export -game=l2 -out=... <file>.ukx`. В каждом `.ukx` 1–3 объекта MeshAnimation (наборы анимаций, внутри десятки sequence; UModel пишет каждый набор в один `.psa`), поэтому «мало анимаций» в списке — это целые сеты.
- Исходные `.ukx`: `animations/Fighter.ukx` (люди, Fighter/FFighter), `Elf.ukx`, `DarkElf.ukx`, `Dwarf.ukx` (+ Orc, Shaman, LineageNPCs*, LineageMonsters*, LineageWeapons и др.); статические меши `staticmeshes/*.usx` (тысячи); текстуры `systextures/*.utx` и `textures/*.utx`.
- Экспортированы 4 пакета целиком (оба пола) в out (потом перенесены): Dwarf 113 `.psk` / 3 `.psa`, Elf 139/3, DarkElf 129/3, Fighter 143/3.
- Flat-структура `out/`: 92 папки комплектов `<race>.<gender>.mNNN/` (race: dwarf, elf, darkelf, human; human = бывший Fighter; gender f/m) и 14 папок `<race>.<gender>.animation/` с `<race>.<gender>.animation.psa` (+ `<race>.<gender>.skirt.animation.psa` для женских). Всего 106 директорий (позже добавился out/blend). Исходные вложенные `out/<Race>/<Race>/` удалены.
- Написан `~/Projects/iwwwanow_garden_local/scripts/prepare_blender.py` (запуск: `blender --background --python scripts/prepare_blender.py -- --all` или `--only pattern`; опции `--out`, `--blend-dir`, `--no-animation`, `--scale`, `--smooth`). Что делает: для каждого комплекта создаёт чистую сцену, импортирует PSK-части через `bpy.ops.psk.import_file`: первую (`_u`) с `components='ALL'` (арматура+меш), остальные с `components='MESH'`, привязывает все меши к общей арматуре (Armature modifier + parent), импортирует основной PSA (`bpy.ops.psa.import_all`, `should_use_config_file=False`, `should_use_fake_user=True`), назначает активной action `Run_Hand_*` (fallback `Run_*`, `Walk_Hand_*`), ставит frame range по активной action, сохраняет `out/blend/<race>.<gender>.<complect>.blend` (compress=True).
- Исправления по фидбеку: сначала по умолчанию была активна первая по алфавиту action (`Atk01_1HS_*`) — пользователь спросил, почему грузится атака; теперь активна `Run_Hand_<Race>`, все actions остаются (89–113 на персонажа) и переключаются в Action Editor. Smooth shading выглядел «скруглённым» (Subdivision Surface не было, только Armature; все полигоны `use_smooth=True`); теперь flat shading по умолчанию, `--smooth` для обратного.
- Проблема волос/«шапок»: в комплекте m000 есть face `_f` и hair-меши `_m00_ah` / `_m00_bh` (плюс дубли-варианты `_u`, `_u00`, `_bh_`). Сначала скрипт исключал все `_ah/_bh` — пользователь сказал, что шапка пропала: в прошлой ревизии было 3 шапки, 2 висели, 1 корректная. Согласно документации Lineage2Elbera (`docs/character-pipeline.md`), `_f` — полая маска лица, `_ah`/`_bh` — front/back hair meshes; часть исходных мешей на 100% привязана к корневой кости `Bip01` (а не к голове), а у `FElf_m000_m00_bh`/`FDarkElf_m000_m00_bh` отдельный 13-костяной риг `Hair01-13`, который надо жёстко привязывать к голове. Текстуры для `_ah`/`_bh` ищутся в `interlude/systextures/<Prefix>.utx`; у мужского дворфа m000 `_ah`-текстур нет (painted-only, только `_bh` cap).
- Итоговая логика скрипта: канонические hair-меши `_mNNN_m00_ah|bh` (варианты `_u`/`_u00`/`_bh_` отбрасываются), для них проверяется наличие текстуры через `umodel -game=l2 -list <systextures/prefix.utx>` (кэш; если umodel/пакет недоступны — оставляет); лицо `_f` и hair-меши жёстко перепривязываются 100% к кости `Bip01_head` (удаляются все vertex groups, создаётся группа `Bip01_head` с весом 1.0; fallback — любая кость `*_head`).
- Итоговые готовые файлы в `out/blend/` (пересобраны 2026-12-22 ~18:29): `dwarf.m.m000.blend` (6 мешей: b,f,g,l,u,bh), `elf.f.m000.blend` (7: +ah,bh), `human.f.m000.blend` (7), `darkelf.f.m000.blend` (7). У всех активная action `Run_Hand_*`, flat shading, голова/волосы на `Bip01_head`, нет висящих ah/bh. Рядом лежат `.blend1` backup-файлы от перезаписи (не чистились). Также ранее проверялся тестовый `dwarf.m.m000..m009` (удалён при очистке out/blend).
- Пользователь спрашивал, как переключать анимации: объяснено — выбрать арматуру, Dope Sheet → Action Editor, дропдаун action; либо Python Console с назначением `arm.animation_data.action` и frame range. Action'ы с Fake User сохраняются.
- Заметки в бэклоге: `~/Projects/iwwwanow_notes/inbox/backlog/2026-12-22.lineage2-modding-blender-linux.md` (вывод по софту/пайплайну), `~/Projects/iwwwanow_notes/inbox/backlog/2026-12-22.lineage2-soft-links-tg-favorites.md` (ссылки на софт сохранены в избранное Telegram). Плюс отдельная заметка по garden: `journal/backlog/2026-12-22_garden-openapi-typing.md` (не относится к L2).

### Решения
- Платный L2 Editor Pro не использовать; бесплатный пайплайн UModel + Blender.
- Использовать оригинальные ассеты L2 вместо ИИ-генерации вторички (пересмотр решения 2026-12-21); сырые файлы клиента не распространять, указывать происхождение, не продавать доступ.
- Активная action по умолчанию — `Run_Hand_*`, а не первая по алфавиту; flat shading по умолчанию, `--smooth` для обратного.
- Hair/face-меши жёстко привязывать к `Bip01_head`; канонические `_mNNN_m00_ah|bh` оставлять только при наличии текстуры, дубли-варианты отбрасывать.

### Проверка
- `umodel -export ...` для 4 пакетов — exit 0, экспортированы 116/143/132/146 объектов.
- После переноса и пересборки: `blender --background --python scripts/prepare_blender.py -- --only dwarf.m.m000 --only elf.f.m000 --only human.f.m000 --only darkelf.f.m000` — 4/4 built, 0 failed; `dwarf.m.m000` 6 meshes/89 actions, `elf.f.m000` 7/92, `human.f.m000` 7/113, `darkelf.f.m000` 7/99.
- Проверка открытием blend: активная action `Run_Hand_MDwarf` / `Run_Hand_FElf` / `Run_Hand_FFighter` / `Run_Hand_FDarkElf`; `smooth_polys=0`; у `_f`, `_ah`, `_bh` единственная vertex group `Bip01_head`; висящих дублей нет.
- В `human.f.m000` при импорте PSK `FFighter_m000_l` предупреждение «Discarded 1 invalid face(s)» (игнорируется).
- Визуальную проверку в GUI делал пользователь (скриншоты Blender: run-поза, куски); родитель проверял структуру/веса программно.

### Подводные камни
- У установленной сборки UModel нет флага `-all`; каждый `.ukx` — это 1–3 MeshAnimation-сета, а не отдельные анимации.
- Smooth shading без Subdivision Surface выглядел «скруглённым»; реальная причина — все полигоны `use_smooth=True`.
- Часть hair-мешей привязана к корневой кости `Bip01`, а у `FElf_m000_m00_bh`/`FDarkElf_m000_m00_bh` отдельный риг `Hair01-13` — без жёсткой перепривязки к `Bip01_head` шапки висят/пропадают.
- У мужского дворфа m000 `_ah`-текстур нет (painted-only, только `_bh` cap).
- Skirt-анимации (`Skirt_F...psa`) не импортируются: у арматуры тела нет костей `S_Bone*`; проверка `has_skirt_bones` в скрипте пропускает skirt, если их нет.

### Остаток
- Текстуры/материалы не импортируются — модели серые, один материал `material_0`; нужно экспортировать `systextures/<Prefix>.utx` через UModel (PNG/TGA), сопоставить UV/материалы и собрать шейдеры (hair alpha и т.п.).
- Собраны только 4 базовых комплекта m000 (dwarf.m, elf.f, human.f, darkelf.f); остальные комплекты брони не собраны (скрипт умеет `--all`, ~92 `.blend`, ~1.5–2 ГБ).
- Не извлечены другие расы/классы: Orc, Shaman, Magic (люди-маги), Orc fighter/mystic, Kamael и т.п.; не извлекались оружие (`LineageWeapons.ukx`), NPC/монстры, статические меши, карты, звуки.
- Анимации бега/остальные actions пока не экспортируются как отдельные клипы/glTF/FBX; `.blend` — рабочий формат просмотра.
- Не решено, как встраивать в игру garden/sphere; намерение пользователя — использовать оригинальные ассеты L2 (вторая жизнь), а не ИИ-генерацию.
- В `out/blend/` остались `.blend1` бекапы.
