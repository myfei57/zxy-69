package comp

type Startup struct {
	stages []string
	index  int
}

func NewStartup(stages []string) *Startup {
	return &Startup{stages: append([]string(nil), stages...)}
}

func (s *Startup) Next() (string, bool) {
	if s.index >= len(s.stages) {
		return "", false
	}
	stage := s.stages[s.index]
	s.index++
	return stage, true
}

func (s *Startup) Remaining() int {
	if s.index >= len(s.stages) {
		return 0
	}
	return len(s.stages) - s.index
}

func (c *Compressor) RunStartup(startup *Startup) bool {
	for {
		_, ok := startup.Next()
		if !ok {
			break
		}
	}
	c.running = true
	return c.running
}

func (c *Compressor) Cooldown(steps int) int {
	if steps < 0 {
		steps = 0
	}
	c.running = false
	return steps
}
