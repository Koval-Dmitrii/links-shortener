# Links Shortener

Сервис сокращения ссылок на Go с двумя хранилищами на выбор (`in-memory` и `PostgreSQL`) и HTTP API.

## API

### Создание короткой ссылки

`POST /api/v1/shorten`

```json
{
  "url": "https://example.com/path?x=1"
}
```

Ответ:

```json
{
  "code": "Abcdef123_",
  "short_url": "https://myapp.com/Abcdef123_"
}
```

### Разрешение кода

`GET /api/v1/resolve?code=Abcdef123_`

Ответ:

```json
{
  "url": "https://example.com/path?x=1"
}
```

Ошибки:

- `400` — невалидный ввод
- `404` — ссылка не найдена
- `500` — внутренняя ошибка

---

## Конфигурация

Пример `.env.example`:

```dotenv
HTTP_ADDR=:8080
BASE_URL=http://localhost:8080
STORAGE=inmemory

CODE_LENGTH=10
CODE_ALPHABET=abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_

HTTP_READ_HEADER_TIMEOUT_SECONDS=5
HTTP_READ_TIMEOUT_SECONDS=10
HTTP_WRITE_TIMEOUT_SECONDS=10
HTTP_IDLE_TIMEOUT_SECONDS=120
HTTP_MAX_HEADER_BYTES=1048576
HTTP_SHUTDOWN_TIMEOUT_SECONDS=30

POSTGRES_DSN=postgres://postgres:postgres@localhost:5432/links_shortener?sslmode=disable
```

---

## Запуск

### Локально

```bash
task run
```

### Docker Compose

```bash
task docker-up
```

Переопределение портов:

```bash
SHORTENER_PORT=18090 POSTGRES_PORT=15490 task docker-up
```

Переопределение DSN для compose:

```bash
POSTGRES_DSN='postgres://postgres:postgres@postgres:5432/links_shortener?sslmode=require' task docker-up
```

Остановка:

```bash
task docker-down
```

---
