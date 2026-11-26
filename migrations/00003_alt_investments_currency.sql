-- Moeda do investimento alternativo (BRL / USD / CRYPTO).
-- Bancos que ja rodaram a 00001 sem a coluna; installs novos ja nascem com ela
-- (ver CREATE TABLE em 00001). StatementBegin evita o goose cortar o DO.

-- +goose Up

-- +goose StatementBegin
ALTER TABLE alt_investments
    ADD COLUMN IF NOT EXISTS currency text NOT NULL DEFAULT 'BRL';
-- +goose StatementEnd

-- +goose StatementBegin
DO $body$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'alt_investments_currency_check'
    ) THEN
        ALTER TABLE alt_investments
            ADD CONSTRAINT alt_investments_currency_check
            CHECK (currency IN ('BRL', 'USD', 'CRYPTO'));
    END IF;
END
$body$;
-- +goose StatementEnd

-- +goose Down

-- +goose StatementBegin
ALTER TABLE alt_investments DROP CONSTRAINT IF EXISTS alt_investments_currency_check;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE alt_investments DROP COLUMN IF EXISTS currency;
-- +goose StatementEnd
