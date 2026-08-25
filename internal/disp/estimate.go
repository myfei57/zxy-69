package disp

func (d *Dispenser) PressureStep(next float64) bool {
	if next <= d.pressure {
		return false
	}
	d.pressure = next
	return true
}
