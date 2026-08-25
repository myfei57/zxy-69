package buffer

func (b *Bank) CorrectedPressure(temperature float64) float64 {
	return b.pressure * (1 + (temperature-20)*0.003)
}

func (b *Bank) Transfer(to *Bank, amount float64) float64 {
	if to == nil || amount <= 0 {
		return b.pressure
	}
	available := b.pressure
	if amount > available {
		amount = available
	}
	b.pressure -= amount
	to.Charge(amount)
	return b.pressure
}
