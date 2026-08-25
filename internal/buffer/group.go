package buffer

func (b *Bank) GroupCapacity(count int) float64 {
	if count <= 0 {
		return 0
	}
	return b.maxPressure * float64(count)
}

func (b *Bank) Chargeable(amount float64) bool {
	return amount > 0 && b.pressure+amount <= b.maxPressure
}
