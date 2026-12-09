-- 002_seed_demo_wallet.sql
-- Демонстрационные данные для ручных проверок (README, curl, requests.http).
--
-- Миграция идемпотентна: повторный запуск не меняет существующие кошельки
-- (ON CONFLICT DO NOTHING), поэтому её безопасно применять к уже созданной базе:
--   docker compose --env-file config.env exec -T db \
--     psql -U wallet -d wallet -f /docker-entrypoint-initdb.d/002_seed_demo_wallet.sql
--   (wallet/wallet — значения DB_USER/DB_NAME по умолчанию)
--
-- ВАЖНО: это не фикстуры автотестов. Integration/concurrency-тесты создают
-- собственные кошельки с уникальными UUID, чтобы не зависеть от этих данных.

INSERT INTO wallets (id, balance)
VALUES
    -- Кошелёк из примеров README и requests.http. Баланс 1000.
    ('550e8400-e29b-41d4-a716-446655440000', 1000),

    -- Кошелёк для нагрузочного теста k6 (tests/load). Баланс 0,
    -- чтобы в прогонах без таймаутов итоговый баланс совпадал
    -- с числом успешных операций.
    ('11111111-1111-1111-1111-111111111111', 0),

    -- Кошелёк с большим балансом для ручных проверок конкурентности.
    ('22222222-2222-2222-2222-222222222222', 1000000),

    -- Пустой кошелёк для проверки ошибки INSUFFICIENT_FUNDS (HTTP 409).
    ('33333333-3333-3333-3333-333333333333', 0)
ON CONFLICT (id) DO NOTHING;

-- Диагностический вывод в лог при инициализации.
SELECT version();
SELECT * FROM wallets;

SELECT column_name, data_type
FROM information_schema.columns
WHERE table_name = 'wallets';