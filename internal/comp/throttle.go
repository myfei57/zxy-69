package comp

func (c *Compressor) Throttle(load float64, maxLoad float64) float64 {
	if maxLoad <= 0 {
		return 0
	}
	ratio := load / maxLoad
	if ratio < 0 {
		return 0
	}
	if ratio > 1 {
		return 100
	}
	return ratio * 100
}

func (c *Compressor) CapacityAt(rated float64, speedPercent float64) float64 {
	if speedPercent < 0 {
		speedPercent = 0
	}
	if speedPercent > 100 {
		speedPercent = 100
	}
	return rated * speedPercent / 100
}
