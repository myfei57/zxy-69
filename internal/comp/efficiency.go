package comp

func (c *Compressor) Efficiency(input float64, output float64) float64 {
	if input <= 0 {
		return 0
	}
	ratio := output / input
	if ratio > 1 {
		return 1
	}
	if ratio < 0 {
		return 0
	}
	return ratio
}
