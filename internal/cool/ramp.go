package cool

type Ramp struct {
	target float64
	step   float64
}

func NewRamp(target float64, step float64) *Ramp {
	return &Ramp{target: target, step: step}
}

func (r *Ramp) Target() float64 {
	return r.target
}

func (r *Ramp) Apply(cooler *Cooler) bool {
	current := cooler.temperature
	if current <= r.target {
		return false
	}
	next := current - r.step
	if next < r.target {
		next = r.target
	}
	cooler.temperature = next
	return true
}

func (r *Ramp) Done(cooler *Cooler) bool {
	return cooler.temperature <= r.target
}
