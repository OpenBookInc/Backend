-- +goose Up
-- +goose StatementBegin

-- =============================================================================
-- balance_transfers
-- Audit trail for every change to the balances table. Rows are inserted
-- automatically by a trigger, so every UPDATE to balances is recorded
-- atomically within the same transaction.
-- =============================================================================
CREATE TABLE balance_transfers (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    starting_balance bigint NOT NULL,
    balance_change bigint NOT NULL,
    ending_balance bigint NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,

    CONSTRAINT balance_transfers_pkey PRIMARY KEY (id),
    CONSTRAINT balance_transfers_user_id_fkey FOREIGN KEY (user_id) REFERENCES auth.users(id)
);

CREATE INDEX idx_balance_transfers_user_id ON balance_transfers USING btree (user_id);

ALTER TABLE balance_transfers ENABLE ROW LEVEL SECURITY;

-- =============================================================================
-- record_balance_transfer
-- AFTER UPDATE trigger on balances. Captures the old and new total_balance
-- and records the delta. Fires within the same transaction as the UPDATE.
-- =============================================================================
CREATE FUNCTION record_balance_transfer() RETURNS trigger AS $$
BEGIN
    INSERT INTO balance_transfers (user_id, starting_balance, balance_change, ending_balance)
    VALUES (
        NEW.user_id,
        OLD.total_balance,
        NEW.total_balance - OLD.total_balance,
        NEW.total_balance
    );
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_balances_record_transfer
    AFTER UPDATE ON balances
    FOR EACH ROW EXECUTE FUNCTION record_balance_transfer();

CREATE TRIGGER trigger_balance_transfers_set_updated_at
    BEFORE UPDATE ON balance_transfers
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER trigger_balance_transfers_set_updated_at ON balance_transfers;
DROP TRIGGER trigger_balances_record_transfer ON balances;
DROP FUNCTION record_balance_transfer();
DROP TABLE balance_transfers;

-- +goose StatementEnd
