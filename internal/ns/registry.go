package ns

func (r *Registry) Find(name string) (Station, bool) {
	for _, station := range r.stations {
		if station.Name == name {
			return station, true
		}
	}
	return Station{}, false
}
