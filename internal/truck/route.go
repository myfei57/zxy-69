package truck

func (t *Truck) RouteMeters(rate float64, timeSeconds float64) float64 {
	if rate < 0 || timeSeconds < 0 {
		return 0
	}
	return rate * timeSeconds
}

func (t *Truck) TransferRemaining(capacity float64, delivered float64) float64 {
	remaining := capacity - delivered
	if remaining < 0 {
		return 0
	}
	return remaining
}
