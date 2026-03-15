-- +goose Up
-- +goose StatementBegin

-- =============================================================================
-- market_outcome_type enum
-- Represents the resolved outcome of a market: over, under, or void.
-- =============================================================================
CREATE TYPE market_outcome_type AS ENUM (
    'over',
    'under',
    'void'
);

-- =============================================================================
-- market_outcomes
-- Stores the resolved outcome for each nba/nfl market. Each market has exactly
-- one outcome, determined by aggregating odds_blaze_market_outcomes across all
-- sportsbooks and validating consistency.
-- =============================================================================
CREATE TABLE market_outcomes (
    market_id uuid NOT NULL,
    market_type market_entity_type NOT NULL,
    outcome market_outcome_type NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,

    CONSTRAINT market_outcomes_pkey PRIMARY KEY (market_id)
);

ALTER TABLE market_outcomes ENABLE ROW LEVEL SECURITY;

CREATE TRIGGER trigger_market_outcomes_set_updated_at
    BEFORE UPDATE ON market_outcomes
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- =============================================================================
-- validate_market_outcome_market_id
-- Ensures the market_id references a valid row in the appropriate market table,
-- using the existing validate_market_ids function.
-- =============================================================================
CREATE FUNCTION validate_market_outcome_market_id() RETURNS trigger AS $$
BEGIN
    PERFORM validate_market_ids(ARRAY[NEW.market_id]);
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_market_outcomes_validate_market_id
    BEFORE INSERT OR UPDATE ON market_outcomes
    FOR EACH ROW EXECUTE FUNCTION validate_market_outcome_market_id();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER trigger_market_outcomes_validate_market_id ON market_outcomes;
DROP FUNCTION validate_market_outcome_market_id();
DROP TRIGGER trigger_market_outcomes_set_updated_at ON market_outcomes;
DROP TABLE market_outcomes;
DROP TYPE market_outcome_type;

-- +goose StatementEnd
