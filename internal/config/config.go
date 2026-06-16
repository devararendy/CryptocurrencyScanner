package config

type Config struct {
	WorkerCount       int
	MinQuoteVolume    float64
	MinQuoteVolumeIDR float64
	VolumeMultiplier  float64
	MinPriceGainPct   float64
	EnableEMA20       bool
	EnableBreakout20  bool
	SortBy            string
}
