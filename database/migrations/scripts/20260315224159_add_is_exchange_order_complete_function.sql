-- +goose Up
-- +goose StatementBegin

-- =============================================================================
-- is_exchange_order_complete
-- Returns true if the given exchange order status represents a terminal state
-- (the order is no longer active on the exchange).
-- =============================================================================
CREATE FUNCTION is_exchange_order_complete(p_status exchange_order_status)
RETURNS BOOLEAN AS $$
BEGIN
    RETURN p_status IN ('cancelled_by_exchange', 'cancelled_by_user', 'fully_filled');
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- =============================================================================
-- get_active_exchange_state (replace)
-- Updated to use is_exchange_order_complete instead of inline status list.
-- =============================================================================
CREATE OR REPLACE FUNCTION get_active_exchange_state()
RETURNS JSONB AS $$
BEGIN
    RETURN jsonb_build_object(
        'orders', COALESCE((
            SELECT jsonb_agg(row_data ORDER BY row_data->>'created_at')
            FROM (
                SELECT jsonb_build_object(
                    'order_id', o.id,
                    'user_id', o.user_id,
                    'order_type', o.order_type,
                    'portion', o.portion,
                    'quantity', o.quantity,
                    'remaining_quantity', o.quantity - calculate_total_filled_quantity(o.id),
                    'slate_id', l.slate_id,
                    'total_units', s.total_units,
                    'lineup_index', l.lineup_index,
                    'legs', l.legs,
                    'created_at', o.created_at
                ) AS row_data
                FROM exchange_orders o
                JOIN exchange_order_states os ON os.order_id = o.id
                JOIN exchange_lineups l ON l.id = o.lineup_id
                JOIN exchange_slates s ON s.id = l.slate_id
                WHERE NOT is_exchange_order_complete(os.status)
            ) sub
        ), '[]'::jsonb),
        'cancel_requests', COALESCE((
            SELECT jsonb_agg(row_data ORDER BY row_data->>'created_at')
            FROM (
                SELECT jsonb_build_object(
                    'order_id', cr.order_id,
                    'created_at', cr.created_at
                ) AS row_data
                FROM exchange_cancel_requests cr
                JOIN exchange_order_states os ON os.order_id = cr.order_id
                WHERE NOT is_exchange_order_complete(os.status)
            ) sub
        ), '[]'::jsonb)
    );
END;
$$ LANGUAGE plpgsql;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Restore original get_active_exchange_state with inline status list
CREATE OR REPLACE FUNCTION get_active_exchange_state()
RETURNS JSONB AS $$
BEGIN
    RETURN jsonb_build_object(
        'orders', COALESCE((
            SELECT jsonb_agg(row_data ORDER BY row_data->>'created_at')
            FROM (
                SELECT jsonb_build_object(
                    'order_id', o.id,
                    'user_id', o.user_id,
                    'order_type', o.order_type,
                    'portion', o.portion,
                    'quantity', o.quantity,
                    'remaining_quantity', o.quantity - calculate_total_filled_quantity(o.id),
                    'slate_id', l.slate_id,
                    'total_units', s.total_units,
                    'lineup_index', l.lineup_index,
                    'legs', l.legs,
                    'created_at', o.created_at
                ) AS row_data
                FROM exchange_orders o
                JOIN exchange_order_states os ON os.order_id = o.id
                JOIN exchange_lineups l ON l.id = o.lineup_id
                JOIN exchange_slates s ON s.id = l.slate_id
                WHERE os.status IN ('received_by_backend', 'submitted_to_exchange', 'resting_on_exchange')
            ) sub
        ), '[]'::jsonb),
        'cancel_requests', COALESCE((
            SELECT jsonb_agg(row_data ORDER BY row_data->>'created_at')
            FROM (
                SELECT jsonb_build_object(
                    'order_id', cr.order_id,
                    'created_at', cr.created_at
                ) AS row_data
                FROM exchange_cancel_requests cr
                JOIN exchange_order_states os ON os.order_id = cr.order_id
                WHERE os.status IN ('received_by_backend', 'submitted_to_exchange', 'resting_on_exchange')
            ) sub
        ), '[]'::jsonb)
    );
END;
$$ LANGUAGE plpgsql;

DROP FUNCTION is_exchange_order_complete(exchange_order_status);

-- +goose StatementEnd
