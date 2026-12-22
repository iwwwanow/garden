---
status: open
topics: [garden, server, openapi, circle, typing]
---
# 2026-12-22 — Garden: OpenAPI в Go-сервере и типизация клиента

Добавить OpenAPI-контракт в Go-сервер по образцу owo: генерация через swag (`scripts/generate-openapi.sh`) и проверка актуальности спецификации в CI. На клиенте (React/TS) генерировать типы из OpenAPI и валидировать ответы в рантайме, например через zod; это закрывает класс ошибок вроде `null` вместо `[]` в JSON-ответе (nil slice в Go).
