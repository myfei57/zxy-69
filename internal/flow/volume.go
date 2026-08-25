package flow

func VolumeFromBaseline(baseline float64, temperature float64) float64 {
	return baseline * (1 + temperature*0.003)
}
