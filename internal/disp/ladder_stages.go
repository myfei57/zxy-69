package disp

type LadderStage struct {
	Name      string
	Pressure  float64
	FlowLimit float64
}

type Ladder struct {
	stages []LadderStage
	index  int
}

func NewLadder(stages []LadderStage) *Ladder {
	return &Ladder{stages: append([]LadderStage(nil), stages...)}
}

func (l *Ladder) Current() (LadderStage, bool) {
	if l.index >= len(l.stages) {
		return LadderStage{}, false
	}
	return l.stages[l.index], true
}

func (l *Ladder) Advance() bool {
	if l.index >= len(l.stages)-1 {
		return false
	}
	l.index++
	return true
}

func (l *Ladder) Total() float64 {
	sum := 0.0
	for _, stage := range l.stages {
		sum += stage.Pressure
	}
	return sum
}
