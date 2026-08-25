package vent

import "math"

const dischargeCoefficient = 0.62

func ReliefCapacity(area float64, upstream float64, downstream float64) float64 {
	if area <= 0 || upstream <= downstream {
		return 0
	}
	return dischargeCoefficient * area * math.Sqrt(2*(upstream-downstream))
}

func (m *Manager) Ventable() bool {
	return m.pressure > 0 && !m.released
}
