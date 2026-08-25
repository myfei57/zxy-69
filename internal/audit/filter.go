package audit

import "time"

func (r *Recorder) Since(after time.Time) []Event {
	out := make([]Event, 0)
	for _, event := range r.events {
		if event.At.After(after) {
			out = append(out, event)
		}
	}
	return out
}

func (r *Recorder) Kinds() []string {
	seen := make(map[string]bool)
	out := make([]string, 0)
	for _, event := range r.events {
		if !seen[event.Kind] {
			seen[event.Kind] = true
			out = append(out, event.Kind)
		}
	}
	return out
}
