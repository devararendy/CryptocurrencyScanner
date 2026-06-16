package models

type SymbolMetrics struct {
	Symbol         string
	CurrentPrice   float64
	YesterdayClose float64
	CurrentVolume  float64
	VolumeMA20     float64
	QuoteVolume    float64
	EMA20          float64
	HighestHigh20D float64
	PriceGainPct   float64
	VolumeRatio    float64
}

type ListSymbolMetrics []SymbolMetrics
