-- Сброс кошелька для нагрузочного теста k6.
-- Запуск (работает в Linux, macOS, PowerShell и CMD):
--   docker compose --env-file config.env cp tests/load/setup.sql db:/tmp/setup.sql
--   docker compose --env-file config.env exec -T db \
--     psql -U wallet -d wallet -f /tmp/setup.sql
--
-- wallet/wallet значения DB_USER/DB_NAME по умолчанию.
-- Если меняли их в config.env, подставьте свои значения.
--
-- Кошелёк создаётся, если его нет (например, на пустой БД без seed-миграции),
-- и всегда приводится к балансу 0. UUID совпадает с migrations/002.

INSERT INTO wallets (id, balance)
VALUES ('11111111-1111-1111-1111-111111111111', 0)
ON CONFLICT (id) DO UPDATE
SET balance = EXCLUDED.balance,
    updated_at = now();
