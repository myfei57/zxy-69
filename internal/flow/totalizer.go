package flow

func (m *Meter) Add(amount float64) {
	m.total += amount
}

func (m *Meter) Total() float64 {
	return m.total
}
