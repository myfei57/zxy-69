package buffer

func (b *Bank) Headroom() float64 {
	headroom := b.maxPressure - b.pressure
	if headroom < 0 {
		return 0
	}
	return headroom
}

func (b *Bank) NeedsCharge(target float64) bool {
	return b.pressure < target && b.pressure < b.maxPressure
}
