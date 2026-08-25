package ns

import "math"

type Location struct {
	Longitude float64
	Latitude  float64
	Altitude  float64
}

func (l Location) Valid() bool {
	return l.Latitude >= -90 && l.Latitude <= 90 && l.Longitude >= -180 && l.Longitude <= 180
}

func DistanceKm(a Location, b Location) float64 {
	const earthRadiusKm = 6371.0
	latA := degreesToRadians(a.Latitude)
	latB := degreesToRadians(b.Latitude)
	deltaLat := degreesToRadians(b.Latitude - a.Latitude)
	deltaLon := degreesToRadians(b.Longitude - a.Longitude)
	h := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(latA)*math.Cos(latB)*math.Sin(deltaLon/2)*math.Sin(deltaLon/2)
	return 2 * earthRadiusKm * math.Asin(math.Sqrt(h))
}

func degreesToRadians(value float64) float64 {
	return value * math.Pi / 180
}
