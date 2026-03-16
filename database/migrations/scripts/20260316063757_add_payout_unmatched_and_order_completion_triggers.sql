-- +goose Up
-- +goose StatementBegin

-- =============================================================================
-- calculate_total_matched_units
-- Returns the total matched units for an exchange order by summing
-- (match.matched_quantity * fill.matched_portion) across all match/fill pairs
-- the order participated in. Returns 0 if the order has no fills.
-- =============================================================================
CREATE FUNCTION calculate_total_matched_units(
    p_order_id UUID
) RETURNS BIGINT AS $$
DECLARE
    v_total BIGINT;
BEGIN
    SELECT COALESCE(SUM(m.matched_quantity * f.matched_portion), 0)
    INTO v_total
    FROM exchange_fills f
    JOIN exchange_matches m ON f.match_id = m.id
    WHERE f.order_id = p_order_id;

    RETURN v_total;
END;
$$ LANGUAGE plpgsql;

-- =============================================================================
-- payout_unmatched
-- Calculates the unmatched units for a completed exchange order and refunds
-- them to the user's balance. Unmatched units =
--   (order.quantity * order.portion) - calculate_total_matched_units(order_id)
-- No-op if unmatched units is zero.
-- =============================================================================
CREATE FUNCTION payout_unmatched(
    p_order_id UUID
) RETURNS void AS $$
DECLARE
    v_order exchange_orders;
    v_total_matched BIGINT;
    v_unmatched BIGINT;
BEGIN
    SELECT * INTO v_order FROM exchange_orders WHERE id = p_order_id;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'Order not found: %', p_order_id;
    END IF;

    v_total_matched := calculate_total_matched_units(p_order_id);
    v_unmatched := (v_order.quantity * v_order.portion) - v_total_matched;

    IF v_unmatched > 0 THEN
        PERFORM add_balance(v_order.user_id, v_unmatched);
    END IF;
END;
$$ LANGUAGE plpgsql;

-- =============================================================================
-- prevent_completed_exchange_order_status_change
-- BEFORE UPDATE trigger on exchange_order_states. Prevents any
-- status change if the order is already in a complete state.
-- =============================================================================
CREATE FUNCTION prevent_completed_exchange_order_status_change()
RETURNS TRIGGER AS $$
BEGIN
    IF is_exchange_order_complete(OLD.status) THEN
        RAISE EXCEPTION 'Cannot update status of completed order %. Current status: %',
            OLD.order_id, OLD.status;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_exchange_order_states_prevent_completed_change
    BEFORE UPDATE ON exchange_order_states
    FOR EACH ROW
    EXECUTE FUNCTION prevent_completed_exchange_order_status_change();

-- =============================================================================
-- handle_exchange_order_completion
-- AFTER INSERT OR UPDATE trigger on exchange_order_states. When the status
-- transitions to a complete state, calls payout_unmatched to refund any
-- unmatched units to the user's balance.
-- =============================================================================
CREATE FUNCTION handle_exchange_order_completion()
RETURNS TRIGGER AS $$
BEGIN
    IF is_exchange_order_complete(NEW.status) THEN
        PERFORM payout_unmatched(NEW.order_id);
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_exchange_order_states_handle_completion
    AFTER INSERT OR UPDATE ON exchange_order_states
    FOR EACH ROW
    EXECUTE FUNCTION handle_exchange_order_completion();

-- +goose StatementEnd
-- +goose StatementBegin

-- =============================================================================
-- cancel_exchange_order_impl (replaces original)
-- Remove refund logic — now handled by the handle_exchange_order_completion trigger.
-- =============================================================================
DROP FUNCTION cancel_exchange_order_impl(UUID, exchange_order_status);

CREATE FUNCTION cancel_exchange_order_impl(
    p_order_id UUID,
    p_cancel_reason exchange_order_status
) RETURNS void AS $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM exchange_orders WHERE id = p_order_id) THEN
        RAISE EXCEPTION 'Order not found: %', p_order_id;
    END IF;

    PERFORM update_exchange_order_status(p_order_id, p_cancel_reason);
END;
$$ LANGUAGE plpgsql;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Restore original cancel_exchange_order_impl with refund logic
DROP FUNCTION cancel_exchange_order_impl(UUID, exchange_order_status);

CREATE FUNCTION cancel_exchange_order_impl(
    p_order_id UUID,
    p_cancel_reason exchange_order_status
) RETURNS void AS $$
DECLARE
    v_order exchange_orders;
    v_total_filled BIGINT;
    v_refund_amount BIGINT;
BEGIN
    SELECT * INTO v_order FROM exchange_orders WHERE id = p_order_id;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'Order not found: %', p_order_id;
    END IF;

    PERFORM update_exchange_order_status(p_order_id, p_cancel_reason);

    v_total_filled := calculate_total_filled_quantity(p_order_id);
    v_refund_amount := v_order.quantity - v_total_filled;

    IF v_refund_amount > 0 THEN
        PERFORM add_balance(v_order.user_id, v_refund_amount);
    END IF;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER trigger_exchange_order_states_handle_completion ON exchange_order_states;
DROP FUNCTION handle_exchange_order_completion();
DROP TRIGGER trigger_exchange_order_states_prevent_completed_change ON exchange_order_states;
DROP FUNCTION prevent_completed_exchange_order_status_change();
DROP FUNCTION payout_unmatched(UUID);
DROP FUNCTION calculate_total_matched_units(UUID);

-- +goose StatementEnd
