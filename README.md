# URL Shortener

Это тестовый сервис для сокращения ссылок на Go.

Сервис умеет:
- создавать короткую ссылку для исходного URL
- возвращать исходный URL по `short_code`
- делать redirect по короткой ссылке
- работать с двумя типами хранилища: `memory` и `postgres`

Основные правила:
- для одного и того же `original_url` всегда возвращается одна и та же короткая ссылка
- `short_code` всегда состоит из `10` символов
- допустимые символы: `A-Z`, `a-z`, `0-9`, `_`

## API

Основные endpoint'ы:
- `POST /api/v1/links` — создать короткую ссылку
- `GET /api/v1/links/{short_code}` — получить исходный URL в JSON
- `GET /{short_code}` — redirect на исходный URL
- `GET /healthz` — liveness probe
- `GET /ready` — readiness probe

Дополнительно:
- `GET /admin/log-level`
- `POST /admin/log-level?level=debug|info|warn|error`

Подробнее контракт описан в:
- `docs/openapi.yaml`
- `docs/api-contract.md`

## Как устроено хранение

В проекте есть две реализации хранилища:
- `memory` — для локальной разработки и простого запуска
- `postgres` — для более реалистичного сценария

Для `postgres` в таблице `links` есть:
- уникальный индекс по `short_code`
- уникальный индекс по `original_url`
- `created_at`
- check constraint на формат `short_code`

SQL-схема лежит в `migrations/001_create_links.sql`.

## Конфигурация

Готовые конфиги:
- `config/memory.yaml`
- `config/postgres.yaml`

Поддерживаются флаги:
- `-storage=memory|postgres`
- `-config=path/to/config.yaml`

Приоритет конфигурации такой:
1. YAML-файл
2. environment variables
3. значения по умолчанию

## Локальный запуск

Запуск с in-memory storage:

```powershell
go run ./cmd/shortener -storage=memory
```

Запуск с postgres storage:

```powershell
go run ./cmd/shortener -storage=postgres
```

Если нужно явно передать конфиг:

```powershell
go run ./cmd/shortener -storage=postgres -config=config/postgres.yaml
```

По умолчанию локальный сервис поднимается на `http://localhost:8080`.

## Запуск через Docker Compose

Поднять Postgres и приложение:

```powershell
docker compose up --build
```

После запуска:
- API будет доступен на `http://localhost:8081`
- PostgreSQL будет доступен на `localhost:5433`

Подключение к PostgreSQL с хоста:
- host: `localhost`
- port: `5433`
- database: `shortener`
- user: `shortener`
- password: `shortener`

Если нужно поднять только PostgreSQL:

```powershell
docker compose up -d postgres
```

## Примеры запросов

Создание ссылки:

```powershell
Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/v1/links" -ContentType "application/json" -Body '{"original_url":"https://example.com/articles/42"}'
```

Получение по `short_code`:

```powershell
curl.exe -i http://localhost:8080/api/v1/links/AbC123xyZ_
```

Redirect:

```powershell
curl.exe -i http://localhost:8080/AbC123xyZ_
```

## Тесты

Запуск unit-тестов:

```powershell
go test ./...
```

Сейчас тестами покрыты:
- service layer
- in-memory repository
- HTTP handlers

## Структура проекта

- `cmd/shortener` — точка входа
- `internal/app` — инициализация приложения и lifecycle
- `internal/config` — загрузка и валидация конфигурации
- `internal/repository` — интерфейсы и реализации хранилища
- `internal/service` — бизнес-логика
- `internal/transport/http/v1` — HTTP API
- `internal/observability` — логирование
- `config` — готовые конфиги
- `migrations` — SQL-схема
- `docs` — OpenAPI и описание API

## Что ещё стоит учитывать

- `memory` storage удобен для разработки, но не подходит для нескольких инстансов сервиса
- в `postgres`-режиме уникальность обеспечивается на уровне БД
- при повторных запросах на один и тот же URL сервис не создаёт новую запись, а возвращает уже существующую
