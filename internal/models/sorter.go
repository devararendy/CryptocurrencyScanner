package models

import (
	"sort"
)

func (data ListSymbolMetrics) SortResults(
	sortBy string,
) {
	switch sortBy {
	case "gain":
		sort.Slice(
			data,
			func(i, j int) bool {
				return data[i].PriceGainPct >
					data[j].PriceGainPct
			},
		)

	default:
		sort.Slice(
			data,
			func(i, j int) bool {
				return data[i].VolumeRatio >
					data[j].VolumeRatio
			},
		)
	}
}
