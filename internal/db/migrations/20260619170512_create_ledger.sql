-- +goose Up

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS ledger (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    name TEXT NOT NULL,
    description TEXT,

    base_currency CHAR(3) NOT NULL,

    status TEXT NOT NULL DEFAULT 'active',

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ledger_status_check
        CHECK (status IN ('active', 'inactive', 'archived')),

    CONSTRAINT ledger_currency_check
        CHECK (char_length(base_currency) = 3)
);

CREATE UNIQUE INDEX ledger_name_unique_idx
ON ledger(name);




-- +goose Down


DROP INDEX IF EXISTS ledger_name_unique_idx;

DROP TABLE IF EXISTS ledger;


