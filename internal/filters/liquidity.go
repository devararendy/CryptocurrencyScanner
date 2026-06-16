package filters

import "bismillah-crypto-screener/internal/models"

type Liquidity struct {
	MinVolume float64
}

func (f Liquidity) Name() string {
	return "liquidity"
}

func (f Liquidity) Match(
	m *models.SymbolMetrics,
) bool {
	return m.QuoteVolume >= f.MinVolume
}
