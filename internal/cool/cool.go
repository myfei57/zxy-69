package cool

type Cooler struct {
	temperature float64
	target      float64
	ready       bool
}

func NewCooler() *Cooler {
	return &Cooler{}
}

func (c *Cooler) Temperature() float64 {
	return c.temperature
}

func (c *Cooler) SetTemperature(value float64) {
	c.temperature = value
}

func (c *Cooler) SetReady(ready bool) {
	c.ready = ready
}
