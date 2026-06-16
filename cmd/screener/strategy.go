package main

import (
	"bismillah-crypto-screener/internal/binance"
	"bismillah-crypto-screener/internal/config"
	"bismillah-crypto-screener/internal/filters"
)

func buildStrategy(symbol string, cfg config.Config, client *binance.Client, idrRate float64) []filters.Filter {
	var strategy []filters.Filter

	if cfg.MinQuoteVolumeIDR != 0 {
		strategy = append(strategy, filters.LiquidityIDR{MinVolume: cfg.MinQuoteVolumeIDR, RateIDR: idrRate})
	} else {
		strategy = append(strategy, filters.Liquidity{MinVolume: cfg.MinQuoteVolume})
	}
	strategy = append(strategy, filters.VolumeSpike{Multiplier: cfg.VolumeMultiplier})
	strategy = append(strategy, filters.PriceGain{MinPct: cfg.MinPriceGainPct})

	if cfg.EnableEMA20 {
		strategy = append(strategy, filters.EMA20{})
	}

	if cfg.EnableBreakout20 {
		strategy = append(strategy, filters.Breakout20{})
	}

	return strategy
}
