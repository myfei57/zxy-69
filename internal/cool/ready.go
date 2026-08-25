package cool

func (c *Cooler) IsReady() bool {
	return c.ready && c.temperature <= c.target
}
