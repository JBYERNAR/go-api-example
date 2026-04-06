# Go Clean Architecture Example

Пример backend-проекта на Go со строгим разделением слоёв по Clean Architecture.

Что реализовано:

- создание заказа
- получение заказа по ID
- список заказов с `limit` и `offset`
- обновление статуса по lifecycle `NEW -> PICKED_UP -> IN_PROGRESS -> READY -> DELIVERED`
- Postgres persistence для `order` и `user` без ORM
- асинхронные уведомления через in-memory event bus
- `cmd/worker` с CLI-командами для заказов
- cron job `check-stuck-orders`
- `user` CRUD с полем `photo`
- storage abstraction для фото с двумя реализациями: local и S3
- unit и transport-тесты

Структура:

- `cmd/http` — точка входа
- `cmd/worker` — worker/CLI entrypoint
- `internal/domain` — сущности, интерфейсы, доменные ошибки
- `internal/usecase` — бизнес-логика
- `internal/transport` — HTTP handlers, DTO и CLI transport
- `internal/infrastructure` — postgres repositories, event bus, логгер, storage adapters
- `internal/bootstrap` — composition root

Запуск:

```bash
export POSTGRES_DSN='postgres://postgres:postgres@localhost:5432/clean_arch?sslmode=disable'
export STORAGE_DRIVER=local
export LOCAL_STORAGE_ROOT=var/storage
go test ./...
go run ./cmd/http
go run ./cmd/worker run
```

HTTP API:

- `POST /orders`
- `GET /orders/{id}`
- `GET /orders?limit=10&offset=0`
- `PATCH /orders/{id}/status`
- `POST /users`
- `GET /users/{id}`
- `GET /users?limit=10&offset=0`
- `PUT /users/{id}`
- `DELETE /users/{id}`
- `GET /health`

Пример создания заказа:

```bash
curl -X POST http://localhost:8080/orders \
  -H 'Content-Type: application/json' \
  -d '{
    "client_name": "John Doe",
    "phone": "+7 777 000 00 00",
    "address": "Aktobe, Abulkhair Khan 10",
    "price": 15000
  }'
```

Пример создания пользователя с фото:

```bash
curl -X POST http://localhost:8080/users \
  -H 'Content-Type: application/json' \
  -d '{
    "email": "john@example.com",
    "name": "John",
    "role": "user",
    "photo": {
      "filename": "avatar.png",
      "content_type": "image/png",
      "data_base64": "aGVsbG8="
    }
  }'
```

CLI команды worker:

```bash
go run ./cmd/worker create-order --name=John --phone=123 --address=Street --price=1000
go run ./cmd/worker list-orders --limit=10 --offset=0
go run ./cmd/worker update-status --id=1 --status=READY
```

Настройка storage:

- `STORAGE_DRIVER=local` и `LOCAL_STORAGE_ROOT=var/storage` для локального диска
- `STORAGE_DRIVER=s3` и `S3_BUCKET`, `S3_REGION`, `S3_ENDPOINT`, `S3_ACCESS_KEY`, `S3_SECRET_KEY` для S3

Настройка Postgres:

- `POSTGRES_DSN` обязателен для `cmd/http` и `cmd/worker`
- SQL-схема лежит в `migrations/000001_create_orders.sql` и `migrations/000002_create_users.sql`
- репозитории написаны на `database/sql` без ORM

Важно: `event bus` по-прежнему `in-memory`, поэтому уведомления остаются process-local и не шарятся между разными процессами HTTP и worker.
