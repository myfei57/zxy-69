package audit

type Aggregate struct {
	Kind  string
	Count int
	Sum   float64
	Min   float64
	Max   float64
}

func (r *Recorder) Aggregate(kind string) Aggregate {
	aggregate := Aggregate{Kind: kind}
	first := true
	for _, event := range r.events {
		if event.Kind != kind {
			continue
		}
		aggregate.Count++
		aggregate.Sum += event.Value
		if first || event.Value < aggregate.Min {
			aggregate.Min = event.Value
		}
		if first || event.Value > aggregate.Max {
			aggregate.Max = event.Value
		}
		first = false
	}
	return aggregate
}

func (a Aggregate) Average() float64 {
	if a.Count == 0 {
		return 0
	}
	return a.Sum / float64(a.Count)
}
