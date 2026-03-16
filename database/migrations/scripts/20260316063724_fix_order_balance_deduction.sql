-- +goose Up
-- +goose StatementBegin

-- =============================================================================
-- create_exchange_order (replaces original)
-- Fix: deduct p_quantity * p_portion (total units) instead of just p_quantity.
-- =============================================================================
DROP FUNCTION create_exchange_order(UUID, UUID, exchange_order_type, BIGINT, BIGINT, BIGINT, exchange_order_status);

CREATE FUNCTION create_exchange_order(
    p_lineup_id UUID,
    p_user_id UUID,
    p_order_type exchange_order_type,
    p_portion BIGINT,
    p_quantity BIGINT,
    p_client_order_id BIGINT,
    p_order_status exchange_order_status
) RETURNS JSONB AS $$
DECLARE
    v_balance_ok BOOLEAN;
    v_order exchange_orders;
    v_order_state exchange_order_states;
BEGIN
    v_balance_ok := try_deduct_balance(p_user_id, p_quantity * p_portion);
    IF NOT v_balance_ok THEN
        RAISE EXCEPTION 'Insufficient balance for user_id: %', p_user_id;
    END IF;

    INSERT INTO exchange_orders (lineup_id, user_id, order_type, portion, quantity, client_order_id)
    VALUES (p_lineup_id, p_user_id, p_order_type, p_portion, p_quantity, p_client_order_id)
    RETURNING * INTO v_order;

    INSERT INTO exchange_order_states (order_id, status)
    VALUES (v_order.id, p_order_status)
    RETURNING * INTO v_order_state;

    RETURN jsonb_build_object(
        'order', row_to_json(v_order)::jsonb,
        'order_state', row_to_json(v_order_state)::jsonb
    );
END;
$$ LANGUAGE plpgsql;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Restore previous version that deducts just p_quantity
DROP FUNCTION create_exchange_order(UUID, UUID, exchange_order_type, BIGINT, BIGINT, BIGINT, exchange_order_status);

CREATE FUNCTION create_exchange_order(
    p_lineup_id UUID,
    p_user_id UUID,
    p_order_type exchange_order_type,
    p_portion BIGINT,
    p_quantity BIGINT,
    p_client_order_id BIGINT,
    p_order_status exchange_order_status
) RETURNS JSONB AS $$
DECLARE
    v_balance_ok BOOLEAN;
    v_order exchange_orders;
    v_order_state exchange_order_states;
BEGIN
    v_balance_ok := try_deduct_balance(p_user_id, p_quantity);
    IF NOT v_balance_ok THEN
        RAISE EXCEPTION 'Insufficient balance for user_id: %', p_user_id;
    END IF;

    INSERT INTO exchange_orders (lineup_id, user_id, order_type, portion, quantity, client_order_id)
    VALUES (p_lineup_id, p_user_id, p_order_type, p_portion, p_quantity, p_client_order_id)
    RETURNING * INTO v_order;

    INSERT INTO exchange_order_states (order_id, status)
    VALUES (v_order.id, p_order_status)
    RETURNING * INTO v_order_state;

    RETURN jsonb_build_object(
        'order', row_to_json(v_order)::jsonb,
        'order_state', row_to_json(v_order_state)::jsonb
    );
END;
$$ LANGUAGE plpgsql;

-- +goose StatementEnd
