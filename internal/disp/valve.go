package disp

import (
	"errors"

	"hydrogenrefuel/internal/cool"
)

var errPrecoolNotReady = errors.New("precooler is not ready")

func (d *Dispenser) openValve() {
	d.valveOpen = true
}

func (d *Dispenser) OpenValve(cooler *cool.Cooler) error {
	if cooler == nil || !cooler.IsReady() {
		return errPrecoolNotReady
	}
	d.openValve()
	return nil
}

func (d *Dispenser) StartFill(cooler *cool.Cooler) error {
	if cooler == nil || !cooler.IsReady() {
		return errPrecoolNotReady
	}
	d.openValve()
	return nil
}
