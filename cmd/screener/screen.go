package main

import (
	"bismillah-crypto-screener/internal/binance"
	"bismillah-crypto-screener/internal/config"
	"bismillah-crypto-screener/internal/models"
	"bismillah-crypto-screener/internal/screener"
	"fmt"
)

func Screen(client *binance.Client, cfg config.Config, symbol string) {
	idrRate, err := client.GetLastPrice(fmt.Sprintf("%sIDR", symbol))
	if err != nil {
		panic(fmt.Errorf("buildStrategy.GetLastPrice: %s, err: %w", symbol, err))
	}

	strategy := buildStrategy(symbol, cfg, client, idrRate)

	symbols, err := client.GetSymbols(symbol)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Scanning %d symbols, pair %s...\n", len(symbols), symbol)

	jobs := make(chan string, len(symbols))
	results := make(chan models.SymbolMetrics, len(symbols))

	wg := screener.StartWorkers(
		cfg.WorkerCount,
		client,
		strategy,
		jobs,
		results,
	)

	go func() {
		for _, s := range symbols {
			jobs <- s
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	var matches []models.SymbolMetrics
	for r := range results {
		matches =
			append(matches, r)
	}

	models.ListSymbolMetrics(matches).SortResults(cfg.SortBy)
	models.ListSymbolMetrics(matches).PrintResults(symbol, idrRate)
}
