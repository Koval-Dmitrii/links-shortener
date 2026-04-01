# Links Shortener

Сервис сокращения ссылок на Go с двумя хранилищами на выбор (`in-memory` и `PostgreSQL`) и HTTP API.


### Главный экран

![Frontend Main](./docs/img/frontend-main.png)

Фронтенд написан с использованием модели Claude Opus 4.5

---

## Безопасность

Коды генерируются через `crypto/rand` с алфавитом из 63 символов и длиной 10 знаков (~60 бит энтропии). 
- Отказался от hash-based подходов (MD5, SHA-256), так как они требуют усечения и создают предсказуемые коды. 
- HMAC с секретным ключом решает проблему предсказуемости, но вводит key management, что создаёт избыточную сложность. 
- Sequential ID уязвим к enumeration attack. 

Выбранный подход не требует управления ключами, обеспечивает независимость кодов и использует rejection sampling для равномерного распределения.

---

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

### Редирект по короткой ссылке

`GET /{code}` → `302 Found` с редиректом на оригинальный URL.

Пример: `GET /Abcdef123_` → редирект на `https://example.com/path?x=1`

### Разрешение кода (API)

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

### Backend

```bash
task backend-run
```

### Frontend

```bash
task frontend-install
task frontend-dev
```

---

## Тестирование

### Unit-тесты

```bash
task test
```

### Интеграционные тесты

```bash
task test-integration
```

---

## Масштабирование

При росте нагрузки узким местом станет БД. 
- Для масштабирования планируется сделать шардирование по коду ссылки. Тут стоит использовать Consistent Hashing
с виртуальными нодами. Это обеспечит равномерную нагрузку и минимизирует перенос данных (~1/N) при добавлении узлов.
- Проблему hot-spots можно решить многоуровневым кэшированием: 
  - Redis с адаптивным TTL для горячих ключей
  - L1-кэш в памяти Go-сервиса для защиты от микро-всплесков
  - кеширование редиректов на уровне CDN.

---
