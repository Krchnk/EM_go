# Subscriptions API

REST-сервис для агрегации данных об онлайн-подписках пользователей.  
Тестовое задание Junior Golang Developer — Effective Mobile.

## Стек

- **Go 1.23**
- **PostgreSQL 16**
- **chi** — HTTP-router
- **pgx/v5** — PostgreSQL driver + pool
- **golang-migrate** — миграции БД
- **swaggo** — Swagger UI
- **Docker Compose** — оркестрация

## Запуск

```bash
docker compose up --build
```

Сервис доступен на `http://localhost:8080`.

Swagger UI: `http://localhost:8080/swagger/index.html`

## Конфигурация

Все переменные окружения задаются в `.env` (см. `.env.example`):

| Переменная   | Описание                       | По умолчанию   |
|--------------|--------------------------------|----------------|
| `APP_PORT`   | Порт HTTP-сервера              | `8080`         |
| `DB_HOST`    | Хост PostgreSQL                | `postgres`     |
| `DB_PORT`    | Порт PostgreSQL                | `5432`         |
| `DB_USER`    | Пользователь БД                | `sub_user`     |
| `DB_PASS`    | Пароль БД                      | `sub_pass`     |
| `DB_NAME`    | Имя базы данных                | `subscriptions`|
| `DB_SSLMODE` | Режим SSL                      | `disable`      |
| `LOG_LEVEL`  | Уровень логирования            | `info`         |

## API

### Эндпоинты

| Метод  | Путь                            | Описание                            |
|--------|---------------------------------|-------------------------------------|
| POST   | `/api/v1/subscriptions`         | Создать подписку                    |
| GET    | `/api/v1/subscriptions`         | Список подписок (с фильтрами)       |
| GET    | `/api/v1/subscriptions/{id}`    | Получить подписку по ID             |
| PUT    | `/api/v1/subscriptions/{id}`    | Обновить подписку                   |
| DELETE | `/api/v1/subscriptions/{id}`    | Удалить подписку                    |
| GET    | `/api/v1/subscriptions/cost`    | Суммарная стоимость за период       |

### Пример создания подписки

```bash
curl -X POST http://localhost:8080/api/v1/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }'
```

### Подсчёт суммарной стоимости

```bash
# За 2025 год, по конкретному пользователю
curl "http://localhost:8080/api/v1/subscriptions/cost?from=01-2025&to=12-2025&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba"

# Отклик
{"total_cost": 400}
```

### Фильтрация списка

```bash
curl "http://localhost:8080/api/v1/subscriptions?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&service_name=Yandex"
```

## Формат дат

`start_date` и `end_date` передаются в формате `MM-YYYY` (например, `07-2025`).

## Миграции

Применяются автоматически при старте сервиса. Файлы миграций находятся в `migrations/`.

## Логирование

Все запросы логируются в формате JSON через `log/slog`:

```json
{"time":"2025-07-01T12:00:00Z","level":"INFO","msg":"request","method":"POST","path":"/api/v1/subscriptions","status":201,"duration":"1.23ms"}
```
