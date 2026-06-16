package indicators

func Highest(
	values []float64,
) float64 {

	if len(values) == 0 {
		return 0
	}

	max := values[0]

	for _, v := range values {

		if v > max {
			max = v
		}
	}

	return max
}
