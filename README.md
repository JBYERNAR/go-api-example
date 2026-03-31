# Go Clean Architecture Example

Пример backend-проекта на Go со строгим разделением слоёв по Clean Architecture.

Что реализовано:

- создание заказа
- получение заказа по ID
- список заказов с `limit` и `offset`
- обновление статуса по lifecycle `NEW -> PICKED_UP -> IN_PROGRESS -> READY -> DELIVERED`
- симуляция уведомлений через логгер
- unit и HTTP-тесты

Структура:

- `cmd/http` — точка входа
- `internal/domain` — сущности, интерфейсы, доменные ошибки
- `internal/usecase` — бизнес-логика
- `internal/transport` — HTTP handlers и DTO
- `internal/infrastructure` — Postgres repository, логгер, notifier
- `internal/bootstrap` — composition root

Запуск:

```bash
export POSTGRES_DSN='postgres://postgres:postgres@localhost:5432/clean_arch?sslmode=disable'
psql "$POSTGRES_DSN" -f migrations/000001_create_orders.sql
go test ./...
go run ./cmd/http
```

HTTP API:

- `POST /orders`
- `GET /orders/{id}`
- `GET /orders?limit=10&offset=0`
- `PATCH /orders/{id}/status`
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

Хранилище заказов реализовано без ORM, на чистом SQL через `database/sql`.
