package leak

type Threshold struct {
	ppm       float64
	limit     float64
	triggered bool
}

func NewThreshold(limit float64) *Threshold {
	return &Threshold{limit: limit}
}

func (t *Threshold) Sample(ppm float64) bool {
	t.ppm = ppm
	t.triggered = ppm > t.limit
	return t.triggered
}

func (t *Threshold) Level() float64 {
	return t.ppm
}

func (t *Threshold) Triggered() bool {
	return t.triggered
}
