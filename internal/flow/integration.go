package flow

func (m *Meter) Integrate(durationSeconds float64) float64 {
	if durationSeconds <= 0 {
		return 0
	}
	amount := m.rate * durationSeconds
	m.total += amount
	return amount
}

func (m *Meter) Reset() {
	m.rate = 0
	m.total = 0
}
