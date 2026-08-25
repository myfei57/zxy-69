package truck

type Telemetry struct {
	ID           string
	Stage        Stage
	Pressure     float64
	Disconnected bool
}

func (t *Truck) Snapshot() Telemetry {
	return Telemetry{
		ID:           t.ID,
		Stage:        t.stage,
		Pressure:     t.Vent.Pressure(),
		Disconnected: t.disconnected,
	}
}

func (t *Truck) RemainingCapacity(capacity float64) float64 {
	remaining := capacity - t.Vent.Pressure()
	if remaining < 0 {
		return 0
	}
	return remaining
}
