-- 001_create_wallets.sql
-- Схема хранения балансов электронных кошельков.
--
-- Миграция идемпотентна: её можно применять повторно как через
-- docker-entrypoint-initdb.d, так и вручную:
--   docker compose --env-file config.env exec -T db \
--     psql -U wallet -d wallet -f /docker-entrypoint-initdb.d/001_create_wallets.sql
--   (wallet/wallet — значения DB_USER/DB_NAME по умолчанию)
--
-- Деньги храним в BIGINT в целых денежных единицах (без дробной части),
-- чтобы избежать ошибок округления float/double.

CREATE TABLE IF NOT EXISTS wallets (
    id         uuid        PRIMARY KEY,
    balance    bigint      NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT wallets_balance_non_negative CHECK (balance >= 0)
);

COMMENT ON TABLE  wallets            IS 'Балансы электронных кошельков';
COMMENT ON COLUMN wallets.id         IS 'Идентификатор кошелька (UUID)';
COMMENT ON COLUMN wallets.balance    IS 'Баланс в целых денежных единицах, >= 0';
COMMENT ON COLUMN wallets.created_at IS 'Момент создания записи';
COMMENT ON COLUMN wallets.updated_at IS 'Момент последнего изменения записи';
