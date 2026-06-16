package indicators

func EMA(values []float64, period int) float64 {
	if len(values) < period {
		return 0
	}

	var sma float64
	for i := 0; i < period; i++ {
		sma += values[i]
	}

	ema := sma / float64(period)
	k := 2.0 / float64(period+1)
	for i := period; i < len(values); i++ {
		ema = values[i]*k +
			ema*(1-k)
	}

	return ema
}
