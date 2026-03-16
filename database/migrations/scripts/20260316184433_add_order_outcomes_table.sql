-- +goose Up
-- +goose StatementBegin

-- Create the order_outcome_type enum
CREATE TYPE order_outcome_type AS ENUM ('win', 'loss', 'void');

-- Create the order_outcomes table
CREATE TABLE order_outcomes (
    order_id uuid NOT NULL,
    outcome order_outcome_type NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT order_outcomes_pkey PRIMARY KEY (order_id),
    CONSTRAINT order_outcomes_order_id_fkey FOREIGN KEY (order_id) REFERENCES exchange_orders(id)
);

-- Standard updated_at trigger
CREATE TRIGGER trigger_order_outcomes_set_updated_at
    BEFORE UPDATE ON order_outcomes
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Row-level security
ALTER TABLE order_outcomes ENABLE ROW LEVEL SECURITY;

-- Payout function for winning orders:
-- Pays out calculate_total_filled_quantity(order_id) * slate.total_units
CREATE FUNCTION payout_winner(p_order_id uuid) RETURNS void
    LANGUAGE plpgsql
    AS $$
DECLARE
    v_user_id UUID;
    v_filled BIGINT;
    v_total_units BIGINT;
    v_payout BIGINT;
BEGIN
    SELECT o.user_id INTO v_user_id
    FROM exchange_orders o
    WHERE o.id = p_order_id;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Order not found: %', p_order_id;
    END IF;

    v_filled := calculate_total_filled_quantity(p_order_id);

    SELECT s.total_units INTO v_total_units
    FROM exchange_orders o
    JOIN exchange_lineups l ON o.lineup_id = l.id
    JOIN exchange_slates s ON l.slate_id = s.id
    WHERE o.id = p_order_id;

    v_payout := v_filled * v_total_units;

    IF v_payout > 0 THEN
        PERFORM add_balance(v_user_id, v_payout);
    END IF;
END;
$$;

-- Payout function for voided orders:
-- Refunds calculate_total_matched_units(order_id) (the money committed to fills)
CREATE FUNCTION payout_void(p_order_id uuid) RETURNS void
    LANGUAGE plpgsql
    AS $$
DECLARE
    v_user_id UUID;
    v_matched_units BIGINT;
BEGIN
    SELECT o.user_id INTO v_user_id
    FROM exchange_orders o
    WHERE o.id = p_order_id;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Order not found: %', p_order_id;
    END IF;

    v_matched_units := calculate_total_matched_units(p_order_id);

    IF v_matched_units > 0 THEN
        PERFORM add_balance(v_user_id, v_matched_units);
    END IF;
END;
$$;

-- Insert function for order outcomes:
-- Verifies the order is complete, inserts the outcome, and triggers the appropriate payout.
CREATE FUNCTION insert_order_outcome(p_order_id uuid, p_outcome order_outcome_type) RETURNS void
    LANGUAGE plpgsql
    AS $$
DECLARE
    v_status exchange_order_status;
BEGIN
    -- Safety check: order must be complete otherwise payout amount may be incorrect
    SELECT os.status INTO v_status
    FROM exchange_order_states os
    WHERE os.order_id = p_order_id;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Order state not found for order_id: %', p_order_id;
    END IF;

    IF NOT is_exchange_order_complete(v_status) THEN
        RAISE EXCEPTION 'Cannot insert outcome for incomplete order %: status is %. Order must be complete otherwise payout amount may be incorrect.', p_order_id, v_status;
    END IF;

    INSERT INTO order_outcomes (order_id, outcome)
    VALUES (p_order_id, p_outcome);

    IF p_outcome = 'win' THEN
        PERFORM payout_winner(p_order_id);
    ELSIF p_outcome = 'void' THEN
        PERFORM payout_void(p_order_id);
    END IF;
    -- loss: no payout
END;
$$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP FUNCTION IF EXISTS insert_order_outcome(uuid, order_outcome_type);
DROP FUNCTION IF EXISTS payout_void(uuid);
DROP FUNCTION IF EXISTS payout_winner(uuid);
DROP TRIGGER IF EXISTS trigger_order_outcomes_set_updated_at ON order_outcomes;
DROP TABLE IF EXISTS order_outcomes;
DROP TYPE IF EXISTS order_outcome_type;

-- +goose StatementEnd
