package vent

type Event struct {
	Stage    string
	Pressure float64
}

func (m *Manager) record(stage string) {
	m.events = append(m.events, Event{Stage: stage, Pressure: m.pressure})
}

func (m *Manager) Events() []Event {
	out := make([]Event, len(m.events))
	copy(out, m.events)
	return out
}

func (m *Manager) Relieve(area float64, downstream float64) float64 {
	relieved := ReliefCapacity(area, m.pressure, downstream)
	m.pressure -= relieved
	if m.pressure < 0 {
		m.pressure = 0
	}
	m.record("relieve")
	if m.pressure <= 0 {
		m.released = true
	}
	return relieved
}
