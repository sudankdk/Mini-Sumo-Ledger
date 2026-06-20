-- +goose Up

CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- =====================================================
-- ACCOUNTING RULES
-- =====================================================

CREATE TABLE accounting_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    ledger_id UUID NOT NULL
        REFERENCES ledger(id)
        ON DELETE CASCADE,

    event_type TEXT NOT NULL,

    debit_account_id UUID NOT NULL
        REFERENCES account(id)
        ON DELETE RESTRICT,

    credit_account_id UUID NOT NULL
        REFERENCES account(id)
        ON DELETE RESTRICT,

    condition JSONB,

    priority INTEGER NOT NULL DEFAULT 100,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_accounting_rules_event_type
    ON accounting_rules(event_type);

CREATE INDEX idx_accounting_rules_ledger
    ON accounting_rules(ledger_id);

-- =====================================================
-- PRODUCTS
-- =====================================================

CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    ledger_id UUID NOT NULL
        REFERENCES ledger(id)
        ON DELETE CASCADE,

    name TEXT NOT NULL,

    type TEXT NOT NULL,

    description TEXT,

    config JSONB NOT NULL DEFAULT '{}'::jsonb,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_products_ledger
    ON products(ledger_id);

-- =====================================================
-- TARIFFS
-- =====================================================

CREATE TABLE tariffs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    ledger_id UUID NOT NULL
        REFERENCES ledger(id)
        ON DELETE CASCADE,

    event_type TEXT NOT NULL,

    fee_type TEXT NOT NULL
        CHECK (fee_type IN ('fixed', 'percentage')),

    value NUMERIC(20,8) NOT NULL,

    currency_code CHAR(3)
        REFERENCES currencies(code),

    revenue_account_id UUID NOT NULL
        REFERENCES account(id)
        ON DELETE RESTRICT,

    condition JSONB,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_tariffs_event_type
    ON tariffs(event_type);

CREATE INDEX idx_tariffs_ledger
    ON tariffs(ledger_id);

-- =====================================================
-- ACCOUNT BALANCES (PROJECTION / CACHE)
-- =====================================================

CREATE TABLE account_balances (
    account_id UUID NOT NULL
        REFERENCES account(id)
        ON DELETE CASCADE,

    currency_code CHAR(3) NOT NULL
        REFERENCES currencies(code),

    debit_total BIGINT NOT NULL DEFAULT 0,

    credit_total BIGINT NOT NULL DEFAULT 0,

    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    PRIMARY KEY (account_id, currency_code)
);

-- =====================================================
-- AUDIT LOGS
-- =====================================================

CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    ledger_id UUID NOT NULL
        REFERENCES ledger(id)
        ON DELETE CASCADE,

    entity_type TEXT NOT NULL,

    entity_id UUID NOT NULL,

    action TEXT NOT NULL,

    before_state JSONB,

    after_state JSONB,

    actor_id UUID,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_audit_logs_ledger
    ON audit_logs(ledger_id);

CREATE INDEX idx_audit_logs_entity
    ON audit_logs(entity_type, entity_id);

CREATE INDEX idx_audit_logs_created_at
    ON audit_logs(created_at DESC);

-- =====================================================
-- SEED CURRENCIES
-- =====================================================

INSERT INTO currencies (code, name, symbol)
VALUES
    ('USD', 'US Dollar', '$'),
    ('EUR', 'Euro', '€'),
    ('NPR', 'Nepalese Rupee', 'Rs')
ON CONFLICT (code) DO NOTHING;

-- +goose Down
DrOP INDEX IF EXISTS idx_audit_logs_created_at;
DROP INDEX IF EXISTS idx_audit_logs_entity;
DROP INDEX IF EXISTS idx_audit_logs_ledger;
DROP INDEX IF EXISTS idx_tariffs_ledger;
DROP INDEX IF EXISTS idx_tariffs_event_type;
DROP INDEX IF EXISTS idx_products_ledger;
DROP INDEX IF EXISTS idx_accounting_rules_ledger;
DROP INDEX IF EXISTS idx_accounting_rules_event_type;
DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS account_balances;
DROP TABLE IF EXISTS tariffs;
DROP TABLE IF EXISTS products;
DROP TABLE IF EXISTS accounting_rules;
