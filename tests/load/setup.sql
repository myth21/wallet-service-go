-- Сброс кошелька для нагрузочного теста k6.
-- Запуск:
--   docker compose --env-file config.env exec -T db \
--     psql -U wallet -d wallet < tests/load/setup.sql
--
-- Кошелёк создаётся, если его нет (например, на пустой БД без seed-миграции),
-- и всегда приводится к балансу 0. UUID совпадает с migrations/002.

INSERT INTO wallets (id, balance)
VALUES ('11111111-1111-1111-1111-111111111111', 0)
ON CONFLICT (id) DO UPDATE
SET balance = EXCLUDED.balance,
    updated_at = now();
