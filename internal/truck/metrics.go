package truck

func (t *Truck) PressureRatio(capacity float64) float64 {
	if capacity <= 0 {
		return 0
	}
	ratio := t.Vent.Pressure() / capacity
	if ratio > 1 {
		return 1
	}
	return ratio
}

func (t *Truck) SafeUnload(amount float64, capacity float64) float64 {
	remaining := t.RemainingCapacity(capacity)
	if amount > remaining {
		amount = remaining
	}
	if amount < 0 {
		amount = 0
	}
	t.Vent.Pressurize(t.Vent.Pressure() + amount)
	return amount
}
