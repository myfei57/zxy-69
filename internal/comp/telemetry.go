package comp

type Telemetry struct {
	Running bool
	Outlet  float64
	Load    float64
}

func (c *Compressor) Snapshot(load float64) Telemetry {
	return Telemetry{Running: c.running, Outlet: c.Outlet(), Load: load}
}
