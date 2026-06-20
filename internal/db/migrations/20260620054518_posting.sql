-- +goose Up
CREATE TABLE IF NOT EXISTS postings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    journal_entry_id UUID NOT NULL
        REFERENCES journal_entries(id)
        ON DELETE CASCADE,

    account_id UUID NOT NULL
        REFERENCES account(id)
        ON DELETE RESTRICT,

    side TEXT NOT NULL
        CHECK (side IN ('debit', 'credit')),

    amount BIGINT NOT NULL
        CHECK (amount > 0),

    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_postings_journal_entry
    ON postings(journal_entry_id);

CREATE INDEX idx_postings_account
    ON postings(account_id);
-- +goose Down
DROP INDEX IF EXISTS idx_postings_account;
DROP INDEX IF EXISTS idx_postings_journal_entry;
DROP TABLE IF EXISTS postings;
