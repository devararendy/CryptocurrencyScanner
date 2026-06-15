package service

const (
	defaultWorkerSize            = 50
	defaultKlineLimit            = 22
	defaultMinVolumeMultiplier   = 2.0
	defaultMinPriceChangeRatio   = 1.05
	defaultMinValueIDR           = 100_000_000
)

type Config struct {
	Pair                 string
	IDRRate              float64
	WorkerSize           int
	KlineLimit           int
	MinVolumeMultiplier  float64
	MinPriceChangeRatio  float64
	MinValueIDR          float64
}

func DefaultConfig(pair string, idrRate float64) Config {
	return Config{
		Pair:                pair,
		IDRRate:             idrRate,
		WorkerSize:          defaultWorkerSize,
		KlineLimit:          defaultKlineLimit,
		MinVolumeMultiplier: defaultMinVolumeMultiplier,
		MinPriceChangeRatio: defaultMinPriceChangeRatio,
		MinValueIDR:         defaultMinValueIDR,
	}
}
