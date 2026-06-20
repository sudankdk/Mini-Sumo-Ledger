-- +goose Up
CREATE TABLE IF NOT EXISTS transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    ledger_id UUID NOT NULL
        REFERENCES ledger(id)
        ON DELETE RESTRICT,

    event_type TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',

    ref TEXT,
    reference_id TEXT,

    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_event_type
        CHECK (length(trim(event_type)) > 0),

    CONSTRAINT chk_status
        CHECK (length(trim(status)) > 0)
);

CREATE INDEX idx_transactions_ledger_id
    ON transactions (ledger_id);

CREATE INDEX idx_transactions_event_type
    ON transactions (event_type);

CREATE INDEX idx_transactions_reference_id
    ON transactions (reference_id);

CREATE INDEX idx_transactions_created_at
    ON transactions (created_at DESC);

CREATE INDEX idx_transactions_metadata
    ON transactions USING GIN (metadata);
-- +goose Down
DROP INDEX IF EXISTS idx_transactions_metadata;
DROP INDEX IF EXISTS idx_transactions_created_at;
DROP INDEX IF EXISTS idx_transactions_reference_id;
DROP INDEX IF EXISTS idx_transactions_event_type;
DROP INDEX IF EXISTS idx_transactions_ledger_id;
DROP TABLE IF EXISTS transactions;