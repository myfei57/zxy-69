package vent

func (m *Manager) Status() string {
	if m.released {
		return "vented"
	}
	if m.pressure > 0 {
		return "pressurized"
	}
	return "idle"
}
