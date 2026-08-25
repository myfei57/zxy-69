package vent

type Purge struct {
	cycles int
	flow   float64
}

func NewPurge(flow float64) *Purge {
	return &Purge{flow: flow}
}

func (p *Purge) Cycle() {
	p.cycles++
}

func (p *Purge) Cycles() int {
	return p.cycles
}

func (p *Purge) Exchanged() float64 {
	return p.flow * float64(p.cycles)
}

func (p *Purge) Complete(target float64) bool {
	return p.Exchanged() >= target
}

func (m *Manager) PurgeNeeded(threshold float64) bool {
	return m.pressure > threshold && !m.released
}

func (m *Manager) VentCycles(target float64) int {
	if target <= 0 || m.pressure <= 0 {
		return 0
	}
	return int(m.pressure/target) + 1
}
