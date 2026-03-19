# URL Shortener

HTTP-сервис на Go для создания коротких ссылок с двумя режимами хранения: `memory` и `postgres`.

## Что умеет сервис

- `POST /api/v1/links` — создаёт короткую ссылку или возвращает уже существующую для того же `original_url`
- `GET /api/v1/links/{short_code}` — возвращает метаданные ссылки в JSON
- `GET /{short_code}` — делает redirect на оригинальный URL
- `GET /healthz` — liveness check
- `GET /ready` — readiness check
- `GET /admin/log-level` и `POST /admin/log-level?level=...` — просмотр и изменение runtime log level

Правила:

- один и тот же `original_url` всегда даёт одну и ту же short link
- `short_code` всегда длиной `10`
- допустимые символы: `A-Z`, `a-z`, `0-9`, `_`

## Конфигурация

Готовые конфиги лежат в:

- `config/memory.yaml`
- `config/postgres.yaml`

Поддерживаются флаги запуска:

- `-storage=memory|postgres`
- `-config=path/to/config.yaml`

Приоритет конфигурации:

1. YAML-файл
2. environment variables
3. значения по умолчанию в struct tags

## Локальный запуск

Запуск с in-memory storage:

```powershell
go run ./cmd/shortener -storage=memory
```

Запуск с postgres storage:

```powershell
go run ./cmd/shortener -storage=postgres
```

Если нужен явный конфиг:

```powershell
go run ./cmd/shortener -storage=postgres -config=config/postgres.yaml
```

## PostgreSQL и миграции

DDL лежит в `migrations/001_create_links.sql`.

Таблица `links` содержит:

- уникальный `short_code`
- уникальный `original_url`
- `created_at`
- check constraint на формат `short_code`

Для отката добавлен `migrations/001_create_links.down.sql`.

## Docker

Сборка образа:

```powershell
docker build -t url-shortener .
```

Запуск контейнера с memory storage:

```powershell
docker run --rm -p 8080:8080 url-shortener -storage=memory
```

Поднять приложение вместе с PostgreSQL:

```powershell
docker compose up --build
```

## Тесты

```powershell
go test ./...
```

Сейчас покрыты unit-тестами:

- service layer
- in-memory repository
- HTTP handlers

## API-документация

- основной OpenAPI entry point: `docs/openapi.yaml`
- краткое описание контракта: `docs/api-contract.md`

## Структура проекта

- `cmd/shortener` — точка входа
- `internal/app` — composition root и lifecycle приложения
- `internal/config` — загрузка и валидация конфига
- `internal/repository` — storage abstractions и реализации
- `internal/service` — бизнес-логика shortener
- `internal/transport/http/v1` — HTTP API, handlers, middleware
- `internal/observability` — logger
- `config` — runtime config files
- `migrations` — SQL schema
- `docs` — API contract и OpenAPI
