package ns

type Registry struct {
	stations map[string]Station
}

func NewRegistry() *Registry {
	return &Registry{stations: make(map[string]Station)}
}

func (r *Registry) Put(station Station) {
	r.stations[station.ID] = station
}

func (r *Registry) Get(id string) (Station, bool) {
	station, ok := r.stations[id]
	return station, ok
}

func (r *Registry) List() []Station {
	out := make([]Station, 0, len(r.stations))
	for _, station := range r.stations {
		out = append(out, station)
	}
	return out
}
