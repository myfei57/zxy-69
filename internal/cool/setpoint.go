package cool

func (c *Cooler) SetTarget(target float64) {
	c.target = target
}

func (c *Cooler) Target() float64 {
	return c.target
}

func (c *Cooler) TargetReached() bool {
	return c.temperature <= c.target
}
