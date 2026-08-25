package disp

type NozzleThermal struct {
	temperature float64
	limit       float64
}

func NewNozzleThermal(limit float64) *NozzleThermal {
	return &NozzleThermal{limit: limit}
}

func (n *NozzleThermal) Update(temperature float64) {
	n.temperature = temperature
}

func (n *NozzleThermal) Temperature() float64 {
	return n.temperature
}

func (n *NozzleThermal) Overheated() bool {
	return n.temperature > n.limit
}
