package comp

import "hydrogenrefuel/internal/vent"

type Compressor struct {
	running bool
	outlet  *vent.Setpoint
}

func NewCompressor(outlet *vent.Setpoint) *Compressor {
	return &Compressor{outlet: outlet}
}

func (c *Compressor) IsRunning() bool {
	return c.running
}

func (c *Compressor) Outlet() float64 {
	if c.outlet == nil {
		return 0
	}
	return c.outlet.Get()
}
