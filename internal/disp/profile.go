package disp

type Profile struct {
	steps []float64
}

func NewProfile(steps []float64) *Profile {
	return &Profile{steps: append([]float64(nil), steps...)}
}

func (p *Profile) Steps() []float64 {
	out := make([]float64, len(p.steps))
	copy(out, p.steps)
	return out
}

func (p *Profile) Total() float64 {
	sum := 0.0
	for _, step := range p.steps {
		sum += step
	}
	return sum
}

func (p *Profile) At(index int) (float64, bool) {
	if index < 0 || index >= len(p.steps) {
		return 0, false
	}
	return p.steps[index], true
}
