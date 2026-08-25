package cool

type Exchange struct {
	load       float64
	delta      float64
	efficiency float64
}

func NewExchange(load float64, delta float64, efficiency float64) *Exchange {
	return &Exchange{load: load, delta: delta, efficiency: efficiency}
}

func (e *Exchange) Cooling() float64 {
	if e.efficiency <= 0 {
		return 0
	}
	return e.load * e.delta * e.efficiency
}

func (e *Exchange) Apply(cooler *Cooler) {
	removed := e.Cooling()
	cooler.temperature -= removed
	if cooler.temperature < 0 {
		cooler.temperature = 0
	}
}
