-- +goose Up
CREATE TABLE IF NOT EXISTS currencies (
    code CHAR(3) PRIMARY KEY, -- USD, NPR, EUR

    name TEXT NOT NULL,
    symbol TEXT,

    decimal_places SMALLINT NOT NULL DEFAULT 2,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS currencies;
