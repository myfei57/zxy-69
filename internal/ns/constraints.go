package ns

func (r *Registry) Count() int {
	return len(r.stations)
}

func (r *Registry) IDs() []string {
	out := make([]string, 0, len(r.stations))
	for id := range r.stations {
		out = append(out, id)
	}
	return out
}
