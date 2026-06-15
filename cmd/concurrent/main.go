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
		service.DefaultConfig("USDT"),
		service.DefaultConfig("USDC"),
		service.DefaultConfig("BTC"),
		service.DefaultConfig("BNB"),
		service.DefaultConfig("ETH"),
	}

	for _, cfg := range screenings {
		results, err := screener.Run(cfg)
		if err != nil {
			panic(err)
		}
		reporter.PrintResults(results)
	}
}
