# chat_api

Небольшой HTTP API для чатов и сообщений (Go + Chi + Postgres + goose миграции).

## Требования

- Go **1.25+**
- Docker + docker-compose (для запуска через контейнеры)

## Запуск через docker-compose

```bash
docker-compose up --build
```

API будет доступен на `http://localhost:8080`.

Postgres будет доступен на `localhost:5432` (пользователь/пароль/БД по умолчанию: `postgres/postgres/chat_api`).

## API эндпоинты

Базовый URL: `http://localhost:8080`

- **Создать чат**
  - `POST /chats/`
  - Body:

```json
{ "title": "My chat" }
```

- **Получить чат + последние сообщения**
  - `GET /chats/{id}?limit=20`
  - `limit` опционален (по умолчанию 20, максимум 100)

- **Удалить чат**
  - `DELETE /chats/{id}`

- **Создать сообщение в чате**
  - `POST /chats/{id}/messages/`
  - Body:

```json
{ "text": "Hello!" }
```



## Тесты

Запуск unit-тестов:

```bash
go test ./...
```

