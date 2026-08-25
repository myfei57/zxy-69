package leak

import "hydrogenrefuel/internal/vent"

type Detector struct {
	active      bool
	fan         *vent.Fan
	normalSpeed float64
}

func NewDetector(fan *vent.Fan, normalSpeed float64) *Detector {
	return &Detector{fan: fan, normalSpeed: normalSpeed}
}

func (d *Detector) Alarm() {
	d.active = true
	d.fan.SetLatch(true)
	d.fan.SetSpeed(100)
}

func (d *Detector) Active() bool {
	return d.active
}
