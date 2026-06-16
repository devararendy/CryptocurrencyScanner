package filters

import "bismillah-crypto-screener/internal/models"

type LiquidityIDR struct {
	MinVolume float64
	RateIDR   float64
}

func (f LiquidityIDR) Name() string {
	return "liquidity-idr"
}

func (f LiquidityIDR) Match(
	m *models.SymbolMetrics,
) bool {
	return m.QuoteVolume >= (f.MinVolume / f.RateIDR)
}
