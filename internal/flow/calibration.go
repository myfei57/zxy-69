package flow

func (m *Meter) Calibrate(factor float64) float64 {
	if factor <= 0 {
		return m.rate
	}
	m.rate *= factor
	return m.rate
}
