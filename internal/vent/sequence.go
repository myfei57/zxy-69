package vent

type ReleaseSequence struct {
	steps []float64
	index int
}

func NewReleaseSequence(steps []float64) *ReleaseSequence {
	return &ReleaseSequence{steps: append([]float64(nil), steps...)}
}

func (s *ReleaseSequence) Next() (float64, bool) {
	if s.index >= len(s.steps) {
		return 0, false
	}
	value := s.steps[s.index]
	s.index++
	return value, true
}

func (s *ReleaseSequence) Remaining() int {
	if s.index >= len(s.steps) {
		return 0
	}
	return len(s.steps) - s.index
}

func (s *ReleaseSequence) Apply(manager *Manager) {
	for {
		step, ok := s.Next()
		if !ok {
			break
		}
		manager.pressure -= step
		if manager.pressure < 0 {
			manager.pressure = 0
		}
	}
	if manager.pressure <= 0 {
		manager.released = true
	}
}
