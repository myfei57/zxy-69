package ns

type Capacity struct {
	DailyKilograms float64
	Bays          int
	PressureMPa   float64
}

func (c Capacity) EffectiveDaily(bayCount int) float64 {
	if bayCount <= 0 {
		return 0
	}
	return c.DailyKilograms * float64(bayCount) / float64(c.Bays)
}

func (c Capacity) WithinPressure(pressure float64) bool {
	return pressure > 0 && pressure <= c.PressureMPa
}
