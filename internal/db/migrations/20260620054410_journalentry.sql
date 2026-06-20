-- +goose Up
CREATE TABLE IF NOT EXISTS journal_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    ledger_id UUID NOT NULL
        REFERENCES ledger(id)
        ON DELETE RESTRICT,

    transaction_id UUID NOT NULL
        REFERENCES transactions(id)
        ON DELETE RESTRICT,

    description TEXT,

    currency_code CHAR(3) NOT NULL
        REFERENCES currencies(code),

    status TEXT NOT NULL DEFAULT 'posted',

    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_journal_entries_transaction
    ON journal_entries(transaction_id);

CREATE INDEX idx_journal_entries_ledger
    ON journal_entries(ledger_id);

CREATE INDEX idx_journal_entries_currency
    ON journal_entries(currency_code);
-- +goose Down
DROP INDEX IF EXISTS idx_journal_entries_currency;
DROP INDEX IF EXISTS idx_journal_entries_ledger;
DROP INDEX IF EXISTS idx_journal_entries_transaction;
DROP TABLE IF EXISTS journal_entries;
