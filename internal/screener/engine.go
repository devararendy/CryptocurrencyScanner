package screener

import (
	"bismillah-crypto-screener/internal/filters"
	"bismillah-crypto-screener/internal/models"
)

func MatchAll(
	m *models.SymbolMetrics,
	filterList []filters.Filter,
) bool {
	for _, f := range filterList {
		if !f.Match(m) {
			return false
		}
	}

	return true
}
