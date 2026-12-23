# wallet-service-go

## Решения

- Go stdlib `net/http` + `database/sql` + `lib/pq`; PostgreSQL, баланс в `BIGINT`.
- Один атомарный `UPDATE ... WHERE balance + delta >= 0` вместо `SELECT` + `UPDATE`.
- `CHECK (balance >= 0)` в БД как последняя защита от отрицательного баланса.
- Единый JSON: успех — `{"data":{...}}`, ошибка — `{"error":{"code","message"}}`.
- Доменные ошибки в `model`, валидация в `service`, HTTP-коды в `handler`.
- Пул `sql.DB`, контекст/таймаут 5 с, лимит тела 1 MiB, проверка `Content-Type`.
- SQL-миграции, seed, unit-тесты, integration-тесты и k6-нагрузка.

## Точки расширения

- `service.WalletRepository` — интерфейс, можно подменить реализацию БД.
- `handler.Routes()` возвращает `http.Handler` — удобно навешивать middleware.
- Коды ошибок и DTO вынесены в константы/структуры.
- Новые маршруты и миграции добавляются без изменения слоёв.

## Ограничения (могли сделать, но не делали)

- Нет идемпотентности (`operationId` / `Idempotency-Key`) — повтор запроса меняет баланс ещё раз.
- Нет списка кошельков, пагинации, фильтров.
- Нет auth, rate limiting, CORS.
- Нет graceful shutdown
- Таймаут отдаёт `504`
- Нет structured logging, метрик, tracing, `X-Request-ID`.
- Нет OpenAPI/Swagger и CI.
- Нет ledger/audit и партиционирования; одна таблица и одна строка на кошелёк.
- Целевая нагрузка — 100 RPS на один кошелёк при `synchronous_commit=on` на эталонном стенде; потолок одного `UPDATE` на кошелёк ~375–443 TPS из-за row lock и fsync. Для 1000 RPS нужен батчинг/group commit, а не отключение `synchronous_commit`.
- `lib/pq` вместо `pgx`, без кэша prepared statements.
