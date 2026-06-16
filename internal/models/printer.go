package models

import (
	"fmt"

	"bismillah-crypto-screener/internal/common"
)

func (data ListSymbolMetrics) PrintResults(pairSymbol string, idrRate float64) {
	fmt.Println()

	fmt.Printf(
		"%-12s %-8s %-8s %-15s %-15s\n",
		"SYMBOL",
		"GAIN%",
		"VOLx",
		"QUOTE VOL "+pairSymbol,
		"QUOTE VOL IDR",
	)

	fmt.Println(
		"----------------------------------------------------------------",
	)

	for _, m := range data {
		fmt.Printf(
			"%-12s %-8.2f %-8.2f %-15s %-15s\n",
			m.Symbol,
			m.PriceGainPct,
			m.VolumeRatio,
			common.FormatThousandSeparator(m.QuoteVolume),
			common.FormatThousandSeparator(m.QuoteVolume*idrRate),
		)
	}

	fmt.Printf(
		"\nMatched: %d\n",
		len(data),
	)
}
