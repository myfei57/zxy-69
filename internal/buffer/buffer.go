package buffer

type Bank struct {
	ID               string
	pressure         float64
	maxPressure      float64
	baselinePressure float64
	revision         int
	isolated         bool
	sealed           bool
}

func NewBank(id string, maxPressure float64) *Bank {
	return &Bank{ID: id, maxPressure: maxPressure}
}

func (b *Bank) Pressure() float64 {
	return b.pressure
}

func (b *Bank) SetPressure(value float64) {
	b.pressure = value
}

func (b *Bank) MaxPressure() float64 {
	return b.maxPressure
}
