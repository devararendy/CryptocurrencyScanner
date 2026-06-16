package filters

import "bismillah-crypto-screener/internal/models"

type VolumeSpike struct {
	Multiplier float64
}

func (f VolumeSpike) Name() string {
	return "volume-spike"
}

func (f VolumeSpike) Match(
	m *models.SymbolMetrics,
) bool {

	return m.CurrentVolume >
		m.VolumeMA20*f.Multiplier
}
