package audit

func (r *Recorder) Latest(kind string) (Event, bool) {
	for i := len(r.events) - 1; i >= 0; i-- {
		if r.events[i].Kind == kind {
			return r.events[i], true
		}
	}
	return Event{}, false
}

func (r *Recorder) Empty() bool {
	return len(r.events) == 0
}
