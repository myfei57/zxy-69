package disp

import (
	"errors"

	"hydrogenrefuel/internal/flow"
)

var errFlowLimit = errors.New("flow exceeds the ladder limit")

func (d *Dispenser) step(next float64) {
	d.pressure = next
}

func (d *Dispenser) StepPressure(meter *flow.Meter, limit float64, next float64) error {
	if meter == nil || !meter.WithinLimit(limit) {
		return errFlowLimit
	}
	d.step(next)
	return nil
}

func (d *Dispenser) AdvancePressure(meter *flow.Meter, limit float64, next float64) error {
	if meter == nil || !meter.WithinLimit(limit) {
		return errFlowLimit
	}
	d.step(next)
	return nil
}
