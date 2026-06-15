package main

import (
	"bismillah-crypto-screener/internal/client"
	"bismillah-crypto-screener/internal/service"
)

func main() {
	exchange := client.NewBinance()
	screener := service.NewScreener(exchange)
	reporter := service.NewReporter()

	screenings := []service.Config{
		service.DefaultConfig("USDT", 17_700),
		service.DefaultConfig("USDC", 17_700),
		service.DefaultConfig("BTC", 1_165_000_000),
	}

	for _, cfg := range screenings {
		results, err := screener.Run(cfg)
		if err != nil {
			panic(err)
		}
		reporter.PrintResults(results)
	}
}
