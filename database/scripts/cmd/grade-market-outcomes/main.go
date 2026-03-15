package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/openbook/population-scripts/client/oddsblaze"
	"github.com/openbook/population-scripts/cmd/common"
	"github.com/openbook/population-scripts/config"
	fetcher_oddsblaze "github.com/openbook/population-scripts/fetcher/oddsblaze"
	"github.com/openbook/population-scripts/persister"
	persister_oddsblaze "github.com/openbook/population-scripts/persister/oddsblaze"
	"github.com/openbook/population-scripts/reader"
	reader_oddsblaze "github.com/openbook/population-scripts/reader/oddsblaze"
	"github.com/openbook/population-scripts/store"
	"github.com/openbook/shared/models/gen"
	"github.com/openbook/shared/utils"
)

// fatal prints an error message to stderr and exits with code 1
func fatal(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "Error: "+format+"\n", args...)
	os.Exit(1)
}

func main() {
	envFile := flag.String("env", "", "path to environment file (default: .env)")
	flag.Parse()

	cfg, err := config.LoadOddsBlazeConfigFromFile(*envFile)
	if err != nil {
		fatal("Failed to load configuration: %v", err)
	}

	ctx := context.Background()

	dbStore, err := common.ConnectToDatabase(ctx, &common.DatabaseConfig{
		Host:     cfg.PGHost,
		Port:     cfg.PGPort,
		Database: cfg.PGDatabase,
		User:     cfg.PGUser,
		Password: cfg.PGPassword,
		KeyPath:  cfg.PGKeyPath,
	})
	if err != nil {
		fatal("%v", err)
	}
	defer dbStore.Close()

	// Convert league config to MarketEntity enum
	leagueName := strings.ToUpper(cfg.OddsBlazeLeague)
	marketEntity, err := marketEntityForLeague(leagueName)
	if err != nil {
		fatal("%v", err)
	}

	gradeOddsBlazeMarkets(ctx, dbStore, cfg, marketEntity, leagueName)
	gradeMarketOutcomes(ctx, dbStore)
}

// gradeOddsBlazeMarkets fetches grading results from the OddsBlaze API for ungraded
// odds_blaze markets and persists them to the odds_blaze_market_outcomes table.
func gradeOddsBlazeMarkets(ctx context.Context, dbStore *store.Store, cfg *config.OddsBlazeConfig, marketEntity gen.MarketEntity, leagueName string) {
	fmt.Println("\nStarting OddsBlaze market grading...")
	fmt.Printf("League: %s\n", leagueName)
	fmt.Println(strings.Repeat("=", 72))

	fmt.Println("Querying ungraded closed OddsBlaze market IDs...")
	ungradedIDs, err := dbStore.GetUngradedOddsBlazeMarketIDs(ctx, marketEntity)
	if err != nil {
		fatal("Failed to query ungraded market IDs: %v", err)
	}
	fmt.Printf("Found %d ungraded OddsBlaze market IDs\n", len(ungradedIDs))

	if len(ungradedIDs) == 0 {
		fmt.Println("No ungraded OddsBlaze markets to process.")
		fmt.Println(strings.Repeat("=", 72))
		return
	}

	apiClient := oddsblaze.NewClient(&oddsblaze.ClientConfig{
		APIKey:         cfg.OddsBlazeAPIKey,
		Timeout:        30 * time.Second,
		RateLimitDelay: time.Duration(cfg.OddsBlazeRateLimitDelayMilliseconds) * time.Millisecond,
	})

	gradedCount := 0
	for i, oddsBlazeID := range ungradedIDs {
		fmt.Printf("  [%d/%d] Grading %s...\n", i+1, len(ungradedIDs), oddsBlazeID)

		graderResp, err := fetcher_oddsblaze.FetchGraderResult(apiClient, oddsBlazeID)
		if err != nil {
			fatal("Failed to fetch grader result for %s: %v", oddsBlazeID, err)
		}

		err = persister_oddsblaze.PersistMarketOutcome(ctx, dbStore, oddsBlazeID, graderResp)
		if err != nil {
			fatal("Failed to persist OddsBlaze market outcome for %s: %v", oddsBlazeID, err)
		}

		gradedCount++
	}

	fmt.Printf("OddsBlaze markets graded: %d\n", gradedCount)
	fmt.Println(strings.Repeat("=", 72))
}

// gradeMarketOutcomes reads all ungraded nba/nfl markets, looks up their associated
// odds_blaze outcomes, determines the resolved market outcome, and inserts into market_outcomes.
func gradeMarketOutcomes(ctx context.Context, dbStore *store.Store) {
	fmt.Println("\nStarting market outcome resolution...")
	fmt.Println(strings.Repeat("=", 72))

	// Step 1: Read all ungraded markets across all leagues
	fmt.Println("Querying ungraded markets...")
	ungradedMarkets, err := reader.ReadUngradedMarkets(ctx, dbStore)
	if err != nil {
		fatal("Failed to read ungraded markets: %v", err)
	}
	fmt.Printf("Found %d ungraded markets\n", len(ungradedMarkets))

	if len(ungradedMarkets) == 0 {
		fmt.Println("No ungraded markets to process.")
		fmt.Println(strings.Repeat("=", 72))
		fmt.Println("Grade market outcomes complete!")
		fmt.Println(strings.Repeat("=", 72))
		return
	}

	// Step 2: Read odds_blaze outcomes for all ungraded markets
	fmt.Println("Reading OddsBlaze outcomes for ungraded markets...")
	marketIDs := make([]utils.UUID, len(ungradedMarkets))
	for i, m := range ungradedMarkets {
		marketIDs[i] = m.MarketID
	}

	oddsBlazeOutcomes, err := reader_oddsblaze.ReadOddsBlazeOutcomesForMarkets(ctx, dbStore, marketIDs)
	if err != nil {
		fatal("Failed to read OddsBlaze outcomes: %v", err)
	}
	fmt.Printf("Found OddsBlaze entries for %d markets\n", len(oddsBlazeOutcomes))

	// Step 3: Determine and persist market outcomes
	fmt.Println("Resolving market outcomes...")
	insertedCount, err := persister.PersistMarketOutcomes(ctx, dbStore, ungradedMarkets, oddsBlazeOutcomes)
	if err != nil {
		fatal("Failed to persist market outcomes: %v", err)
	}

	fmt.Println("\n" + strings.Repeat("=", 72))
	fmt.Println("Grade Market Outcomes Summary:")
	fmt.Println(strings.Repeat("=", 72))
	fmt.Printf("Market outcomes resolved: %d\n", insertedCount)
	fmt.Println("\n" + strings.Repeat("=", 72))
	fmt.Println("Grade market outcomes complete!")
	fmt.Println(strings.Repeat("=", 72))
}

// marketEntityForLeague converts a league name string to its MarketEntity enum value.
func marketEntityForLeague(league string) (gen.MarketEntity, error) {
	switch league {
	case "NBA":
		return gen.MarketEntityNbaMarket, nil
	case "NFL":
		return gen.MarketEntityNflMarket, nil
	default:
		return "", fmt.Errorf("unsupported league: %s", league)
	}
}
