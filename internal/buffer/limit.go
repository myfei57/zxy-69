package buffer

func (b *Bank) Under(limit float64) bool {
	return b.pressure < limit
}

func (b *Bank) Over(limit float64) bool {
	return b.pressure > limit
}
