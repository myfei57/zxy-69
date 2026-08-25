package vent

type Fan struct {
	speed float64
	latch bool
}

func NewFan() *Fan {
	return &Fan{}
}

func (f *Fan) SetSpeed(value float64) {
	f.speed = value
}

func (f *Fan) Speed() float64 {
	return f.speed
}

func (f *Fan) SetLatch(on bool) {
	f.latch = on
}

func (f *Fan) Latch() bool {
	return f.latch
}
