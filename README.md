# wallet-service-go

REST-сервис управления балансом кошельков: Go, PostgreSQL, Docker Compose.

## Требования

- Docker Desktop / Docker Engine с Compose v2 (`docker compose`);
- Go 1.27+ — только для локальных тестов.

`make` **не требуется**: все основные команды ниже работают в Linux, macOS,
Windows PowerShell и CMD.

## Быстрый старт

### 1. Создать config.env

Linux / macOS:

```bash
cp config.env.example config.env
```

Windows PowerShell:

```powershell
Copy-Item config.env.example config.env
```

Windows CMD:

```bat
copy config.env.example config.env
```

### 2. Собрать и запустить

Одинаково для всех ОС:

```bash
docker compose --env-file config.env up -d --build
```

На первом старте миграции из `migrations/` применяются автоматически: создаётся
таблица `wallets` и демо-кошелёк.

Порты по умолчанию (из `config.env.example`): приложение — `8080` на хосте,
PostgreSQL — `5433` на хосте. Если вы изменили `APP_PORT` или `POSTGRES_PORT`
в `config.env`, подставляйте свои значения в примерах ниже (например, при
`APP_PORT=18080` адрес будет `http://localhost:18080/...`). Внутри контейнера
приложение всегда слушает `8080`, `APP_PORT` задаёт только порт на хосте.

### 3. Проверить (для значений по умолчанию)

Linux / macOS:

```bash
curl http://localhost:8080/api/v1/wallets/550e8400-e29b-41d4-a716-446655440000
```

Windows PowerShell / CMD (используйте `curl.exe`, а не алиас PowerShell):

```powershell
curl.exe http://localhost:8080/api/v1/wallets/550e8400-e29b-41d4-a716-446655440000
```

Ожидаемый ответ:

```json
{"data":{"walletId":"550e8400-...","balance":1000}}
```

POST — Linux / macOS:

```bash
curl -X POST http://localhost:8080/api/v1/wallet -H "Content-Type: application/json" -d '{"walletId":"550e8400-e29b-41d4-a716-446655440000","operationType":"DEPOSIT","amount":500}'
```

POST — Windows PowerShell (используйте `curl.exe`, одинарные кавычки сохраняют JSON):

```powershell
curl.exe -X POST http://localhost:8080/api/v1/wallet -H "Content-Type: application/json" -d '{"walletId":"550e8400-e29b-41d4-a716-446655440000","operationType":"DEPOSIT","amount":500}'
```

POST — Windows CMD (кавычки экранируются):

```bat
curl.exe -X POST http://localhost:8080/api/v1/wallet -H "Content-Type: application/json" -d "{\"walletId\":\"550e8400-e29b-41d4-a716-446655440000\",\"operationType\":\"DEPOSIT\",\"amount\":500}"
```

Ошибки возвращаются в едином виде:

```json
{"error":{"code":"INSUFFICIENT_FUNDS","message":"Insufficient funds"}}
```

## Универсальные команды

| Задача | Команда |
|---|---|
| Собрать и запустить | `docker compose --env-file config.env up -d --build` |
| Запустить без пересборки | `docker compose --env-file config.env up -d` |
| Логи | `docker compose --env-file config.env logs -f` |
| Статус | `docker compose --env-file config.env ps` |
| Перезапустить app | `docker compose --env-file config.env restart app` |
| Остановить | `docker compose --env-file config.env down` |
| Остановить и удалить БД | `docker compose --env-file config.env down -v` |

Если установлен старый Docker Compose, замените `docker compose` на
`docker-compose`.

## Тесты

Unit- и handler-тесты (работают на всех ОС):

```bash
go test ./...
```

Интеграционные тесты требуют запущенную PostgreSQL:

```bash
docker compose --env-file config.env up -d db
```

В `TEST_DATABASE_URL` порт `5433` — это `POSTGRES_PORT` из `config.env`. Если
меняли его, замените порт в строке подключения.

Linux / macOS:

```bash
TEST_DATABASE_URL='postgres://wallet:wallet@127.0.0.1:5433/wallet?sslmode=disable' \
  go test ./tests/integration/...
```

Windows PowerShell:

```powershell
$env:TEST_DATABASE_URL="postgres://wallet:wallet@127.0.0.1:5433/wallet?sslmode=disable"
go test ./tests/integration/...
```

Windows CMD:

```bat
set TEST_DATABASE_URL=postgres://wallet:wallet@127.0.0.1:5433/wallet?sslmode=disable && go test ./tests/integration/...
```

Таблицы и миграции тесты применяют сами. Без `TEST_DATABASE_URL` интеграционные
тесты пропускаются. Флаг `-race` опционален и на Windows требует
дополнительный toolchain.

Нагрузочный тест k6 и результаты — в `tests/load/README.md`.

## Makefile (Linux / macOS, опционально)

Если установлен `make`, доступны сокращения:

| Команда | Действие |
|---|---|
| `make up-d` | `docker compose ... up -d --build` |
| `make up` | `docker compose ... up --build` |
| `make run` | `docker compose ... up -d` |
| `make logs` | `docker compose ... logs -f` |
| `make ps` | `docker compose ... ps` |
| `make down` | `docker compose ... down` |
| `make clean` | `docker compose ... down -v` |
| `make dev` | БД в Docker, приложение локально через `go run` |

`make dev` рассчитан на POSIX-shell (Linux/macOS). На Windows запускайте всё
через `docker compose`.

## Конфигурация

| Переменная | Назначение |
|---|---|
| `APP_PORT` | порт приложения на хосте (по умолчанию `8080`) |
| `POSTGRES_PORT` | порт PostgreSQL на хосте (по умолчанию `5433`) |
| `POSTGRES_DB` / `POSTGRES_USER` / `POSTGRES_PASSWORD` | БД в контейнере |
| `DB_HOST` / `DB_PORT` | адрес БД для приложения (внутри compose — `db:5432`) |
| `DB_MAX_OPEN_CONNS` / `DB_MAX_IDLE_CONNS` / `DB_CONN_MAX_LIFETIME` | пул соединений |

`config.env` исключён из git. Внутри контейнера приложение всегда слушает
`8080`; `APP_PORT` задаёт только порт на хосте.

## Документация

- архитектурные решения, точки расширения и ограничения — `ADR.md`;
- известные замечания и TODO — `issues.md`;
- спецификация и план — `sdd/`;
- нагрузочный тест — `tests/load/README.md`.

Если нужна чистая БД: `docker compose --env-file config.env down -v`, затем
снова `up -d --build`. Миграции применяются только к пустому volume.
