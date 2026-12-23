# Нагрузочный тест (k6)

Сценарий использует `executor constant-arrival-rate` с целевой интенсивностью 1000 итераций в секунду. 
k6 планирует запускать итерации с заданной частотой. 
Если доступных виртуальных пользователей не хватает для выполнения запланированных итераций, они учитываются в `dropped_iterations`.

## Состав

| Файл | Назначение |
|---|---|
| `loadtest.js` | k6-сценарий: `POST /api/v1/wallet`, `DEPOSIT 1` |
| `setup.sql` | сброс нагрузочного кошелька `1111...` в баланс `0` |

Пороговые значения в `loadtest.js`:

- `http_req_failed < 1%` доля неуспешных HTTP-запросов меньше 1%;
- `p95 < 50 ms` 95% запросов выполняются быстрее 50 мс;
- `dropped_iterations = 0` нет пропущенных итераций (k6 реально отправил все запросы);
- `server_5xx = 0` сервер не возвращает ошибки HTTP 5xx;
- `successful_ops > 0` есть хотя бы одна успешная операция.

## Запуск

```bash
# 1. Сбросить кошелёк
#    cp + -f работает одинаково в Linux, macOS, PowerShell и CMD.
docker compose --env-file config.env cp tests/load/setup.sql db:/tmp/setup.sql
docker compose --env-file config.env exec -T db \
  psql -U wallet -d wallet -f /tmp/setup.sql

# 2. Прогнать 1000 RPS x 30s
docker compose --env-file config.env --profile testing run --rm k6

# 3. Сверить баланс с числом успешных операций
docker compose --env-file config.env exec -T db \
  psql -U wallet -d wallet -tAc \
  "SELECT balance FROM wallets WHERE id='11111111-1111-1111-1111-111111111111';"
```

`wallet` в командах — значения `DB_USER` и `DB_NAME` по умолчанию.
Если меняли их в `config.env`, подставьте свои.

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

При `synchronous_commit=on` PostgreSQL ожидает подтверждения записи WAL на устойчивое хранилище перед подтверждением транзакции. Поскольку все операции обновляют одну строку, они также конкурируют за row-level lock. На данном окружении измеренная производительность составила около 375 TPS. Это результат конкретного стенда, а не универсальный предел PostgreSQL.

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

При перегрузке часть запросов может получить `504` уже **после** коммита `UPDATE`: клиент не дождался ответа, но баланс при этом изменился.

Поэтому `balance` (фактически сохранённое количество единиц на кошельке) может быть больше `successful_ops` (количество операций, которые сценарий k6 посчитал успешными). В прогонах выше разница составляет 3–4 операции.

Это следствие отсутствия идемпотентности: `operationId` или `Idempotency-Key`, поэтому повторный запрос может изменить баланс ещё раз.

Сверка «баланс == число успешных ответов» корректна только для прогонов без таймаутов (например, с `synchronous_commit=off`).
