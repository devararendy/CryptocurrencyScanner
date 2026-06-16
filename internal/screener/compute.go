package screener

import (
	"fmt"

	"bismillah-crypto-screener/internal/binance"
	"bismillah-crypto-screener/internal/indicators"
	"bismillah-crypto-screener/internal/models"

	"github.com/rs/zerolog/log"
)

func toFloat(v interface{}) float64 {
	switch x := v.(type) {
	case string:
		var f float64
		fmt.Sscanf(x, "%f", &f)
		return f

	case float64:
		return x

	default:
		return 0
	}
}

func ComputeMetrics(
	symbol string,
	klines []binance.Kline,
) (*models.SymbolMetrics, error) {
	if len(klines) < 21 {
		return nil, fmt.Errorf("need >=21 candles")
	}

	last := klines[len(klines)-1]
	prev := klines[len(klines)-2]
	currentPrice := toFloat(last[4])
	yesterdayClose := toFloat(prev[4])
	currentVolume := toFloat(last[5])
	quoteVolumeUSD := toFloat(last[7])

	var volumeSum float64
	for i := len(klines) - 21; i < len(klines)-1; i++ {
		volumeSum += toFloat(klines[i][5])
	}

	volumeMA20 := volumeSum / 20
	highPrices := make([]float64, 0, 20)
	closePrices := make([]float64, 0, len(klines)-1)

	for i := 0; i < len(klines)-1; i++ {
		closePrices = append(closePrices, toFloat(klines[i][4]))
	}

	for i := len(klines) - 21; i < len(klines)-1; i++ {
		highPrices = append(highPrices, toFloat(klines[i][2]))
	}

	ema20 := indicators.EMA(closePrices, 20)
	highest20 := indicators.Highest(highPrices)
	priceGainPct := (currentPrice - yesterdayClose) / yesterdayClose * 100
	volumeRatio := currentVolume / volumeMA20

	metric := &models.SymbolMetrics{
		Symbol:         symbol,
		CurrentPrice:   currentPrice,
		YesterdayClose: yesterdayClose,
		CurrentVolume:  currentVolume,
		VolumeMA20:     volumeMA20,
		QuoteVolume:    quoteVolumeUSD,
		EMA20:          ema20,
		HighestHigh20D: highest20,
		PriceGainPct:   priceGainPct,
		VolumeRatio:    volumeRatio,
	}

	// log.Printf("stock: %s, metric: %+v", symbol, metric)
	log.Debug().Any("metric", metric).Msgf("metric - stock: %s", symbol)
	return metric, nil
}
