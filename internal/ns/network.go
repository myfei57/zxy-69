package ns

type Network struct {
	stations map[string]Station
}

func NewNetwork() *Network {
	return &Network{stations: make(map[string]Station)}
}

func (n *Network) Add(station Station) {
	n.stations[station.ID] = station
}

func (n *Network) Nearest(origin Location) (Station, float64, bool) {
	var best Station
	bestDistance := 0.0
	found := false
	for _, station := range n.stations {
		distance := DistanceKm(origin, station.Location)
		if !found || distance < bestDistance {
			best = station
			bestDistance = distance
			found = true
		}
	}
	return best, bestDistance, found
}

func (n *Network) Count() int {
	return len(n.stations)
}
