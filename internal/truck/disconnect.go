package truck

import "errors"

var errHoseUnderPressure = errors.New("hose is still under pressure")

func (t *Truck) Disconnect() error {
	if t.Vent.Pressure() > maxVentPressure {
		return errHoseUnderPressure
	}
	t.disconnected = true
	return nil
}

func (t *Truck) UnloadEnd() error {
	t.Vent.Release()
	return t.Disconnect()
}
