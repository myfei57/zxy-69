package cool

func (c *Cooler) Stable(threshold float64) bool {
	return c.temperature <= threshold && c.ready
}
