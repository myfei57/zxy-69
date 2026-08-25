package flow

type Alarm struct {
	limit     float64
	triggered bool
}

func NewAlarm(limit float64) *Alarm {
	return &Alarm{limit: limit}
}

func (a *Alarm) Evaluate(meter *Meter) bool {
	a.triggered = meter.rate > a.limit
	return a.triggered
}

func (a *Alarm) Triggered() bool {
	return a.triggered
}

func (a *Alarm) Clear() {
	a.triggered = false
}
