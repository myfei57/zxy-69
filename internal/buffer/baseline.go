package buffer

func (b *Bank) Baseline() float64 {
	return b.baselinePressure
}

func (b *Bank) Revision() int {
	return b.revision
}

func (b *Bank) Recalibrate(pressure float64) {
	b.pressure = pressure
	b.baselinePressure = pressure
	b.revision++
}
