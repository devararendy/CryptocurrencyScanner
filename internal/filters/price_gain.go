package filters

import "bismillah-crypto-screener/internal/models"

type PriceGain struct {
	MinPct float64
}

func (f PriceGain) Name() string {
	return "price-gain"
}

func (f PriceGain) Match(
	m *models.SymbolMetrics,
) bool {

	return m.PriceGainPct >= f.MinPct
}
