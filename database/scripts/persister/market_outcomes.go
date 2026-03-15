package persister

import (
	"context"
	"fmt"

	reader_oddsblaze "github.com/openbook/population-scripts/reader/oddsblaze"
	"github.com/openbook/population-scripts/store"
	"github.com/openbook/shared/models/gen"
)

// PersistMarketOutcomes determines the outcome for each ungraded market by aggregating
// odds_blaze outcomes across all sportsbooks. For each market:
//   - If it has zero odds_blaze entries, skip silently.
//   - If any odds_blaze outcome is missing (not yet graded), skip.
//   - If all odds_blaze outcomes are populated, validate complementary over/under consistency
//     and insert the resolved outcome.
//
// Returns the number of market outcomes inserted.
func PersistMarketOutcomes(
	ctx context.Context,
	dbStore *store.Store,
	ungradedMarkets []store.UngradedMarket,
	oddsBlazeOutcomes reader_oddsblaze.MarketOddsBlazeOutcomes,
) (int, error) {
	insertedCount := 0

	for _, market := range ungradedMarkets {
		entries, hasEntries := oddsBlazeOutcomes[market.MarketID]
		if !hasEntries || len(entries) == 0 {
			continue
		}

		outcome, ok, err := resolveMarketOutcome(entries)
		if err != nil {
			return insertedCount, fmt.Errorf("market_id %s: %w", market.MarketID, err)
		}
		if !ok {
			continue
		}

		err = dbStore.InsertMarketOutcome(ctx, &store.MarketOutcomeForInsert{
			MarketID:   market.MarketID,
			MarketType: market.MarketType,
			Outcome:    outcome,
		})
		if err != nil {
			return insertedCount, fmt.Errorf("market_id %s: %w", market.MarketID, err)
		}

		insertedCount++
	}

	return insertedCount, nil
}

// resolveMarketOutcome examines all odds_blaze entries for a single market and determines
// the market outcome. Returns:
//   - (outcome, true, nil) if all entries have outcomes and are consistent
//   - ("", false, nil) if any entry is missing an outcome (skip)
//   - ("", false, error) if outcomes are inconsistent
func resolveMarketOutcome(entries []reader_oddsblaze.OddsBlazeMarketEntry) (gen.MarketOutcome, bool, error) {
	for _, e := range entries {
		if e.Outcome == nil {
			return "", false, nil
		}
	}

	// All outcomes are populated — normalize each to the "over" perspective
	var resolvedOutcome *gen.MarketOutcome
	for _, e := range entries {
		normalized, err := normalizeToOverPerspective(e.Side, *e.Outcome)
		if err != nil {
			return "", false, fmt.Errorf("odds_blaze_id %s: %w", e.OddsBlazeID, err)
		}

		if resolvedOutcome == nil {
			resolvedOutcome = &normalized
		} else if *resolvedOutcome != normalized {
			return "", false, fmt.Errorf(
				"inconsistent outcomes: previously resolved %q but odds_blaze_id %s (side=%s, outcome=%s) resolves to %q",
				*resolvedOutcome, e.OddsBlazeID, e.Side, *e.Outcome, normalized,
			)
		}
	}

	return *resolvedOutcome, true, nil
}

// normalizeToOverPerspective converts an odds_blaze outcome + side to the market outcome
// from the "over" perspective:
//   - over + Win   → over
//   - over + Loss  → under
//   - under + Win  → under
//   - under + Loss → over
//   - any + Void   → void
func normalizeToOverPerspective(side gen.MarketSide, outcome gen.OddsBlazeMarketOutcome) (gen.MarketOutcome, error) {
	if outcome == gen.OddsBlazeMarketOutcomeVoid {
		return gen.MarketOutcomeVoid, nil
	}

	switch {
	case side == gen.MarketSideOver && outcome == gen.OddsBlazeMarketOutcomeWin:
		return gen.MarketOutcomeOver, nil
	case side == gen.MarketSideOver && outcome == gen.OddsBlazeMarketOutcomeLoss:
		return gen.MarketOutcomeUnder, nil
	case side == gen.MarketSideUnder && outcome == gen.OddsBlazeMarketOutcomeWin:
		return gen.MarketOutcomeUnder, nil
	case side == gen.MarketSideUnder && outcome == gen.OddsBlazeMarketOutcomeLoss:
		return gen.MarketOutcomeOver, nil
	default:
		return "", fmt.Errorf("unexpected side=%s outcome=%s combination", side, outcome)
	}
}
