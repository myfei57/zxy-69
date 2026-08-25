package audit

func (r *Recorder) Count(kind string) int {
	total := 0
	for _, event := range r.events {
		if event.Kind == kind {
			total++
		}
	}
	return total
}
