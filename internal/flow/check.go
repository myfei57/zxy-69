package flow

func (m *Meter) WithinLimit(limit float64) bool {
	return !m.tripped && m.rate <= limit
}

func (m *Meter) MarkTripped() {
	m.tripped = true
}

func (m *Meter) ClearTrip() {
	m.tripped = false
}
