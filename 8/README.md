# Users API

REST API для управления пользователями на Go (стандартный `net/http`, Go 1.22+) и PostgreSQL.

## Быстрый старт

```bash
docker compose up -d        # PostgreSQL
go mod tidy                 # подтянуть зависимости (создаст go.sum)
go run .                    # сервер на :8080, таблица создаётся автоматически
go test ./...               # unit-тесты (БД не нужна)
```

Переменные окружения:

| Переменная     | По умолчанию                                                        |
|----------------|---------------------------------------------------------------------|
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/users?sslmode=disable` |
| `PORT`         | `8080`                                                              |

## Структура

```
main.go                      запуск, graceful shutdown
internal/user/               модель, валидация, интерфейс Repository
internal/storage/postgres.go реализация Repository на PostgreSQL
internal/api/                маршруты, обработчики, централизованные ошибки
internal/api/users_test.go   тесты всех маршрутов (in-memory репозиторий)
docs/openapi.yaml            спецификация OpenAPI 3
```

## Модель пользователя

| Поле         | Тип      | Правила                          |
|--------------|----------|----------------------------------|
| `id`         | int64    | генерируется сервером            |
| `name`       | string   | 2–100 символов                   |
| `email`      | string   | корректный email, уникальный     |
| `age`        | int      | 1–150                            |
| `created_at` | datetime | генерируется сервером            |
| `updated_at` | datetime | обновляется при `PUT`            |

## Маршруты

| Метод    | Путь           | Описание                              | Успех |
|----------|----------------|---------------------------------------|-------|
| `GET`    | `/users`       | список с пагинацией и фильтрами       | 200   |
| `GET`    | `/users/{id}`  | один пользователь                     | 200   |
| `POST`   | `/users`       | создать                               | 201   |
| `PUT`    | `/users/{id}`  | полностью обновить (все поля нужны)   | 200   |
| `DELETE` | `/users/{id}`  | удалить                               | 204   |

### Параметры `GET /users`

| Параметр  | Описание                               | По умолчанию |
|-----------|----------------------------------------|--------------|
| `page`    | номер страницы (≥ 1)                   | 1            |
| `limit`   | размер страницы (1–100)                | 20           |
| `name`    | подстрока имени, без учёта регистра    | —            |
| `age`     | точный возраст                         | —            |
| `min_age` | минимальный возраст                    | —            |
| `max_age` | максимальный возраст                   | —            |

## Формат ошибок

Все ошибки возвращаются в едином виде:

```json
{
  "error": {
    "code": "validation_failed",
    "message": "переданные данные некорректны",
    "details": { "email": "некорректный email" }
  }
}
```

| HTTP | `code`                          | Когда                                        |
|------|---------------------------------|----------------------------------------------|
| 400  | `invalid_id`                    | id не положительное целое                    |
| 400  | `invalid_json` / `empty_body`   | битый JSON, неизвестные поля, пустое тело    |
| 404  | `not_found`                     | пользователя нет                             |
| 409  | `email_taken`                   | email уже занят                              |
| 413  | `body_too_large`                | тело больше 1 МБ                             |
| 422  | `validation_failed`             | ошибки валидации (`details` — по полям)      |
| 500  | `internal_error`                | непредвиденная ошибка (детали только в логе) |

## Примеры

```bash
# создать
curl -i -X POST localhost:8080/users -H 'Content-Type: application/json' \
  -d '{"name":"Alice","email":"alice@example.com","age":30}'
# 201 Created, Location: /users/1
# {"id":1,"name":"Alice","email":"alice@example.com","age":30,"created_at":"...","updated_at":"..."}

# список: имя содержит "ali", возраст 25–40, вторая страница по 10
curl 'localhost:8080/users?name=ali&min_age=25&max_age=40&page=2&limit=10'
# {"data":[...],"meta":{"page":2,"limit":10,"total":14,"total_pages":2}}

# получить
curl localhost:8080/users/1

# обновить
curl -X PUT localhost:8080/users/1 -H 'Content-Type: application/json' \
  -d '{"name":"Alice Smith","email":"alice@example.com","age":31}'

# удалить
curl -i -X DELETE localhost:8080/users/1      # 204 No Content

# ошибка валидации
curl -X POST localhost:8080/users -H 'Content-Type: application/json' \
  -d '{"name":"A","email":"bad","age":0}'
# 422 {"error":{"code":"validation_failed",...,"details":{"age":"...","email":"...","name":"..."}}}
```

Полная спецификация: [`docs/openapi.yaml`](docs/openapi.yaml) (можно открыть в Swagger Editor).
