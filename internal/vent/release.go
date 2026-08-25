package vent

func (m *Manager) Release() {
	m.pressure = 0
	m.released = true
}

func (m *Manager) Released() bool {
	return m.released
}
