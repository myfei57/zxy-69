package truck

import "hydrogenrefuel/internal/vent"

const maxVentPressure = 0.2

type Truck struct {
	ID           string
	Vent         *vent.Manager
	stage        Stage
	disconnected bool
}

func NewTruck(id string, ventManager *vent.Manager) *Truck {
	return &Truck{ID: id, Vent: ventManager}
}

func (t *Truck) Disconnected() bool {
	return t.disconnected
}
