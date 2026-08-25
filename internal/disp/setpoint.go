package disp

import "hydrogenrefuel/internal/vent"

type OutletWriter struct {
	setpoint *vent.Setpoint
}

func NewOutletWriter(setpoint *vent.Setpoint) *OutletWriter {
	return &OutletWriter{setpoint: setpoint}
}

func (w *OutletWriter) Write(value float64) {
	w.setpoint.Set(value)
}
