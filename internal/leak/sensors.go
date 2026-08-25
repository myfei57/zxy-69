package leak

type SensorArray struct {
	levels []float64
}

func NewSensorArray(count int) *SensorArray {
	return &SensorArray{levels: make([]float64, count)}
}

func (s *SensorArray) Set(index int, level float64) {
	if index < 0 || index >= len(s.levels) {
		return
	}
	s.levels[index] = level
}

func (s *SensorArray) Maximum() float64 {
	max := 0.0
	for _, level := range s.levels {
		if level > max {
			max = level
		}
	}
	return max
}

func (s *SensorArray) Count() int {
	return len(s.levels)
}
