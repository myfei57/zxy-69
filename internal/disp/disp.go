package disp

type Dispenser struct {
	nozzle    Nozzle
	valveOpen bool
	pressure  float64
}

func NewDispenser() *Dispenser {
	return &Dispenser{}
}

func (d *Dispenser) ValveOpen() bool {
	return d.valveOpen
}

func (d *Dispenser) Pressure() float64 {
	return d.pressure
}
