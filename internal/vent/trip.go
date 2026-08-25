package vent

func (m *Manager) Trip(pressure float64) bool {
	if pressure < 0 || m.pressure <= pressure {
		return false
	}
	m.pressure = pressure
	return true
}
