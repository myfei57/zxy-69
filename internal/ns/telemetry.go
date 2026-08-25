package ns

func (r *Registry) Telemetry() map[string]Station {
	out := make(map[string]Station, len(r.stations))
	for id, station := range r.stations {
		out[id] = station
	}
	return out
}
