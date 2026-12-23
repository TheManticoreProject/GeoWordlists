package utils

import "math"

// HaversineDistance calculates the great-circle distance between two points on Earth using the haversine formula.
// It takes (latitude, longitude) pairs in degrees and returns the distance in meters.
func HaversineDistance(origin, destination [2]float64) float64 {
	lat1, lon1 := origin[0], origin[1]
	lat2, lon2 := destination[0], destination[1]

	// Earth radius in meters
	const radius = 6371009.0

	dlat := math.Pi / 180.0 * (lat2 - lat1)
	dlon := math.Pi / 180.0 * (lon2 - lon1)

	lat1Rad := math.Pi / 180.0 * lat1
	lat2Rad := math.Pi / 180.0 * lat2

	a := math.Sin(dlat/2)*math.Sin(dlat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(dlon/2)*math.Sin(dlon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return radius * c
}
