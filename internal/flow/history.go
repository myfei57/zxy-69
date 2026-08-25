package flow

type History struct {
	values []float64
	size   int
}

func NewHistory(size int) *History {
	if size < 1 {
		size = 1
	}
	return &History{size: size}
}

func (h *History) Add(value float64) {
	h.values = append(h.values, value)
	if len(h.values) > h.size {
		h.values = h.values[len(h.values)-h.size:]
	}
}

func (h *History) Average() float64 {
	if len(h.values) == 0 {
		return 0
	}
	sum := 0.0
	for _, value := range h.values {
		sum += value
	}
	return sum / float64(len(h.values))
}

func (h *History) Peak() float64 {
	peak := 0.0
	for _, value := range h.values {
		if value > peak {
			peak = value
		}
	}
	return peak
}
