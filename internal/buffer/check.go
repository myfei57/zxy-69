package buffer

func (b *Bank) AllowRamp(bankID string, target float64) bool {
	if bankID != b.ID {
		return false
	}
	return b.pressure < b.maxPressure && target <= b.maxPressure
}
