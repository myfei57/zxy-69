package comp

type SurgeDetector struct {
	threshold float64
	window    []float64
}

func NewSurgeDetector(threshold float64, windowSize int) *SurgeDetector {
	return &SurgeDetector{threshold: threshold, window: make([]float64, 0, windowSize)}
}

func (s *SurgeDetector) Observe(value float64) {
	s.window = append(s.window, value)
	if len(s.window) > cap(s.window) {
		s.window = s.window[len(s.window)-cap(s.window):]
	}
}

func (s *SurgeDetector) Variance() float64 {
	if len(s.window) < 2 {
		return 0
	}
	mean := s.Mean()
	sum := 0.0
	for _, value := range s.window {
		delta := value - mean
		sum += delta * delta
	}
	return sum / float64(len(s.window))
}

func (s *SurgeDetector) Mean() float64 {
	if len(s.window) == 0 {
		return 0
	}
	sum := 0.0
	for _, value := range s.window {
		sum += value
	}
	return sum / float64(len(s.window))
}

func (s *SurgeDetector) Triggered() bool {
	return s.Variance() > s.threshold
}
