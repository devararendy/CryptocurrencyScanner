package service

import (
	"bismillah-crypto-screener/internal/model"
	"fmt"
	"strings"
)

type Reporter struct{}

func NewReporter() *Reporter {
	return &Reporter{}
}

func (r *Reporter) PrintResults(results []model.Result) {
	fmt.Println()
	fmt.Printf(
		"%-15s %-10s %-10s %-15s\n",
		"SYMBOL",
		"GAIN%",
		"VOLx",
		"VALUE(IDR)",
	)
	fmt.Println(strings.Repeat("-", 60))

	for _, result := range results {
		fmt.Printf(
			"%-15s %-9.2f %-9.2f %-15s\n",
			result.Symbol,
			result.PriceChange,
			result.Volume/result.VolumeMA20,
			formatThousandSeparator(result.ValueIDR),
		)
	}

	fmt.Printf("\nMatched: %d symbols\n", len(results))
}
