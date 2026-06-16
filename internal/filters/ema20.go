package filters

import "bismillah-crypto-screener/internal/models"

type EMA20 struct{}

func (f EMA20) Name() string {
	return "ema20"
}

func (f EMA20) Match(
	m *models.SymbolMetrics,
) bool {
	return m.CurrentPrice > m.EMA20
}
