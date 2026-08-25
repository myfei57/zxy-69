package flow

type Meter struct {
	rate    float64
	total   float64
	tripped bool
}

func NewMeter() *Meter {
	return &Meter{}
}

func (m *Meter) Rate() float64 {
	return m.rate
}

func (m *Meter) SetRate(value float64) {
	m.rate = value
}
