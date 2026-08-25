package flow

func DensityAt(temperature float64) float64 {
	return 0.0899 * (1 - (temperature-20)*0.003)
}
