# Нагрузочный тест (k6)

Сценарий проверяет требование ТЗ: **1000 RPS на один кошелёк**.
Это не 1000 одновременных запросов, а постоянная интенсивность
`constant-arrival-rate`: k6 отправляет ровно 1000 итераций в секунду и
следит, чтобы не было `dropped_iterations`.

## Состав

| Файл | Назначение |
|---|---|
| `loadtest.js` | k6-сценарий: `POST /api/v1/wallet`, `DEPOSIT 1` |
| `setup.sql` | сброс нагрузочного кошелька `1111...` в баланс `0` |

Пороговые значения в `loadtest.js`:

- `http_req_failed < 1%`;
- `p95 < 50 ms`;
- `dropped_iterations = 0` (k6 реально отправил все запросы);
- `5xx = 0`;
- `successful_ops > 0`.

## Запуск

```bash
# 1. Сбросить кошелёк
docker compose --env-file config.env exec -T db \
  psql -U wallet -d wallet < tests/load/setup.sql

# 2. Прогнать 1000 RPS x 30s
docker compose --env-file config.env --profile testing run --rm k6

# 3. Сверить баланс с числом успешных операций
docker compose --env-file config.env exec -T db \
  psql -U wallet -d wallet -tAc \
  "SELECT balance FROM wallets WHERE id='11111111-1111-1111-1111-111111111111';"
```

Другие параметры:

```bash
LOAD_RATE=500 LOAD_DURATION=10s \
  docker compose --env-file config.env --profile testing run --rm k6
```

## Результаты на текущем окружении

12 CPU, PostgreSQL в Docker с `synchronous_commit=on` (по умолчанию),
`DB_MAX_OPEN_CONNS=32`.

| Прогон | Успешных | Факт. RPS | p95 | 5xx | dropped | Баланс |
|---|---:|---:|---:|---:|---:|---:|
| smoke 100 RPS × 5s | 500 | 100 | 3.4 ms | 0 | 0 | 500 |
| 1000 RPS × 30s, пул 2 | 12 619 | 443 | 5 s | 1 686 | 15 695 | 12 623 |
| 1000 RPS × 30s, пул 32 | 11 946 | 424 | 5 s | 1 789 | 16 265 | 11 949 |
| 500 RPS × 10s, пул 32 | 2 293 | 231 | 5 s | 917 | 1 791 | 2 294 |
| **1000 RPS × 30s, sync=off** | **30 001** | **1000** | **0.45 ms** | **0** | **0** | **30 001** |

## Почему при `synchronous_commit=on` не выходит 1000 RPS

Все запросы меняют **одну и ту же строку**, поэтому PostgreSQL сериализует
`UPDATE` на row lock. Каждая транзакция ждёт commit, а commit ждёт `fsync` WAL.
На этом хосте `fsync` даёт ~2.7 ms на коммит, то есть потолок ≈ 375 TPS.

Проверка напрямую через `pgbench` (32 клиента, один `UPDATE` на транзакцию):

| Режим | TPS |
|---|---:|
| `synchronous_commit=on` | 375 |
| `synchronous_commit=off` | 27 694 |

Это не проблема пула соединений и не проблема Go: увеличение
`DB_MAX_OPEN_CONNS` с 2 до 32 результат не изменило. Узкое место —
durability-настройка PostgreSQL и сериализация одной строки.

## Как воспроизвести прохождение 1000 RPS

Только для нагрузочного стенда, **не для production**: при
`synchronous_commit=off` PostgreSQL не ждёт записи WAL на диск перед ответом,
поэтому при падении сервера можно потерять последние подтверждённые операции.

```bash
# включить
docker compose --env-file config.env exec -T db \
  psql -U wallet -d wallet -c "ALTER DATABASE wallet SET synchronous_commit = off;"

# приложение должно переподключиться — новые соединения получат настройку
docker compose --env-file config.env up -d --force-recreate app

# прогнать тест (см. раздел «Запуск»)

# вернуть безопасное значение
docker compose --env-file config.env exec -T db \
  psql -U wallet -d wallet -c "ALTER DATABASE wallet RESET synchronous_commit;"
docker compose --env-file config.env up -d --force-recreate app
```

## Важно про сверку баланса

При перегрузке часть запросов получает `504` уже **после** коммита `UPDATE`:
клиент не дождался ответа, но баланс изменился. Поэтому `balance` может быть
больше `successful_ops` (в прогонах выше — на 3–4). Это следствие отсутствия
идемпотентности: в ТЗ `operationId`/`Idempotency-Key` нет, повторный запрос
меняет баланс ещё раз. Сверка «баланс == число успешных ответов» корректна
только для прогонов без таймаутов (например, с `synchronous_commit=off`).
