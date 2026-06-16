package filters

import "bismillah-crypto-screener/internal/models"

type Breakout20 struct{}

func (f Breakout20) Name() string {
	return "breakout20"
}

func (f Breakout20) Match(
	m *models.SymbolMetrics,
) bool {
	return m.CurrentPrice >= m.HighestHigh20D*0.995
}
