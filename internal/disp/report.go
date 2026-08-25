package disp

type Report struct {
	ValveOpen bool
	Pressure  float64
	Latched   bool
}

func (d *Dispenser) Snapshot() Report {
	return Report{ValveOpen: d.valveOpen, Pressure: d.pressure, Latched: d.nozzle.latched}
}

func (d *Dispenser) Reset() {
	d.valveOpen = false
	d.pressure = 0
	d.nozzle.latched = false
	d.nozzle.current = ""
}
