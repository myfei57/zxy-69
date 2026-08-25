package buffer

func (b *Bank) Decay(rate float64) float64 {
	if rate < 0 {
		rate = 0
	}
	b.pressure -= rate
	if b.pressure < 0 {
		b.pressure = 0
	}
	return b.pressure
}

func (b *Bank) Charge(amount float64) float64 {
	if amount < 0 {
		return b.pressure
	}
	b.pressure += amount
	if b.pressure > b.maxPressure {
		b.pressure = b.maxPressure
	}
	return b.pressure
}

func (b *Bank) FillRatio() float64 {
	if b.maxPressure <= 0 {
		return 0
	}
	return b.pressure / b.maxPressure
}
