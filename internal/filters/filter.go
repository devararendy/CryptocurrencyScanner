package filters

import "bismillah-crypto-screener/internal/models"

type Filter interface {
	Name() string
	Match(*models.SymbolMetrics) bool
}
