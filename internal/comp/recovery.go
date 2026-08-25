package comp

func (c *Compressor) Recover(pressure float64) bool {
	if pressure <= 0 {
		return false
	}
	c.running = true
	c.outlet.Set(pressure)
	return true
}
