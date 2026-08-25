package flow

func (m *Meter) OverLimit(limit float64) bool {
	return m.rate > limit
}

func (m *Meter) Remaining(target float64) float64 {
	remaining := target - m.total
	if remaining < 0 {
		return 0
	}
	return remaining
}
