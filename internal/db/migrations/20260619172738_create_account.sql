-- +goose Up
CREATE TABLE IF NOT EXISTS account (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    ledger_id UUID NOT NULL REFERENCES ledger(id),

    parent_id UUID REFERENCES account(id),

    code TEXT NOT NULL,
    name TEXT NOT NULL,

    type TEXT NOT NULL,

    description TEXT,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT account_unique_code UNIQUE (ledger_id, code),

    CONSTRAINT account_self_parent_check CHECK (id <> parent_id)
);
-- +goose Down
DROP TABLE IF EXISTS account;
