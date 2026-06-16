package main

import (
	"flag"

	"bismillah-crypto-screener/internal/binance"
	"bismillah-crypto-screener/internal/config"

	"github.com/rs/zerolog"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	debug := flag.Bool("debug", false, "sets log level to debug")

	flag.Parse()

	// Default level for this example is info, unless debug flag is present
	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	if *debug {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	}

	cfg := config.Config{
		WorkerCount:       50,
		MinQuoteVolumeIDR: 100_000_000,
		VolumeMultiplier:  2.5,
		MinPriceGainPct:   5,
		EnableEMA20:       true,
		EnableBreakout20:  true,
		SortBy:            "volume",
	}

	client := binance.NewClient()

	Screen(client, cfg, "USDT")
	Screen(client, cfg, "USDC")
	Screen(client, cfg, "BTC")
	Screen(client, cfg, "BNB")
}
