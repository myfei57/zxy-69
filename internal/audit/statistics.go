package audit

func (r *Recorder) Statistics() map[string]Aggregate {
	out := make(map[string]Aggregate)
	for _, kind := range r.Kinds() {
		out[kind] = r.Aggregate(kind)
	}
	return out
}

func (r *Recorder) TotalValue() float64 {
	sum := 0.0
	for _, event := range r.events {
		sum += event.Value
	}
	return sum
}
