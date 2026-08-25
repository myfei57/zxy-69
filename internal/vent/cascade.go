package vent

func (m *Manager) Cascade(downstream float64) bool {
	if m.pressure <= downstream {
		return false
	}
	m.pressure = downstream
	return true
}
