package vent

type Manager struct {
	pressure float64
	released bool
	events   []Event
}

func NewManager() *Manager {
	return &Manager{}
}

func (m *Manager) Pressure() float64 {
	return m.pressure
}

func (m *Manager) Pressurize(value float64) {
	m.pressure = value
	m.released = false
}
