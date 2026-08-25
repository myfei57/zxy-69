package disp

func (d *Dispenser) ReadyToFill() bool {
	return !d.nozzle.latched && !d.valveOpen
}

func (d *Dispenser) EstimateFill(target float64, rate float64) float64 {
	if rate <= 0 {
		return 0
	}
	return target / rate
}
