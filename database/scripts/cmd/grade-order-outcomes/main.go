package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/openbook/population-scripts/cmd/common"
	"github.com/openbook/population-scripts/config"
	"github.com/openbook/population-scripts/persister"
	"github.com/openbook/population-scripts/reader"
	"github.com/openbook/population-scripts/store"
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

	cfg, err := config.LoadOrderOutcomesConfigFromFile(*envFile)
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

	gradeOrderOutcomes(ctx, dbStore)
}

func gradeOrderOutcomes(ctx context.Context, dbStore *store.Store) {
	fmt.Println("\nStarting order outcome grading...")
	fmt.Println(strings.Repeat("=", 72))

	// Step 1: Read completed ungraded orders
	fmt.Println("Querying completed ungraded orders...")
	orders, err := reader.ReadCompletedUngradedOrders(ctx, dbStore)
	if err != nil {
		fatal("Failed to read completed ungraded orders: %v", err)
	}
	fmt.Printf("Found %d completed ungraded orders\n", len(orders))

	if len(orders) == 0 {
		fmt.Println("No completed ungraded orders to process.")
		fmt.Println(strings.Repeat("=", 72))
		fmt.Println("Grade order outcomes complete!")
		fmt.Println(strings.Repeat("=", 72))
		return
	}

	// Step 2: Collect unique market IDs and read market outcomes
	marketIDSet := make(map[utils.UUID]struct{})
	for _, order := range orders {
		for _, leg := range order.Lineup.Legs {
			marketIDSet[leg.MarketID] = struct{}{}
		}
	}

	marketIDs := make([]utils.UUID, 0, len(marketIDSet))
	for id := range marketIDSet {
		marketIDs = append(marketIDs, id)
	}
	fmt.Printf("Found %d unique market IDs across orders\n", len(marketIDs))

	fmt.Println("Reading market outcomes...")
	marketOutcomes, err := reader.ReadMarketOutcomesForMarkets(ctx, dbStore, marketIDs)
	if err != nil {
		fatal("Failed to read market outcomes: %v", err)
	}

	resolvedCount := 0
	for _, outcome := range marketOutcomes {
		if outcome != nil {
			resolvedCount++
		}
	}
	fmt.Printf("Found %d resolved market outcomes out of %d markets\n", resolvedCount, len(marketOutcomes))

	// Step 3: Determine and persist order outcomes
	fmt.Println("Resolving order outcomes...")
	insertedCount, err := persister.PersistOrderOutcomes(ctx, dbStore, orders, marketOutcomes)
	if err != nil {
		fatal("Failed to persist order outcomes: %v", err)
	}

	fmt.Println("\n" + strings.Repeat("=", 72))
	fmt.Println("Grade Order Outcomes Summary:")
	fmt.Println(strings.Repeat("=", 72))
	fmt.Printf("Order outcomes resolved: %d\n", insertedCount)
	fmt.Println("\n" + strings.Repeat("=", 72))
	fmt.Println("Grade order outcomes complete!")
	fmt.Println(strings.Repeat("=", 72))
}
