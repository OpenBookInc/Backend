-- +goose Up
-- +goose StatementBegin

-- Rename the enum type
ALTER TYPE market_outcome_result RENAME TO odds_blaze_market_outcome_type;

-- Rename the column in odds_blaze_market_outcomes
ALTER TABLE odds_blaze_market_outcomes RENAME COLUMN result TO outcome;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE odds_blaze_market_outcomes RENAME COLUMN outcome TO result;
ALTER TYPE odds_blaze_market_outcome_type RENAME TO market_outcome_result;

-- +goose StatementEnd
