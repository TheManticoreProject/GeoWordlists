package utils

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func ParseCoordinates(coordinates string) (float64, float64, error) {
	coordinates = strings.ReplaceAll(coordinates, " ", "")
	coordinates = strings.Trim(coordinates, "()")

	parts := strings.Split(coordinates, ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid coordinates format")
	}

	latitude, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid latitude format")
	}
	if math.IsNaN(latitude) || latitude < -90 || latitude > 90 {
		return 0, 0, fmt.Errorf("latitude must be between -90 and 90 degrees")
	}

	longitude, err := strconv.ParseFloat(parts[1], 64)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid longitude format")
	}
	if math.IsNaN(longitude) || longitude < -180 || longitude > 180 {
		return 0, 0, fmt.Errorf("longitude must be between -180 and 180 degrees")
	}

	return latitude, longitude, nil
}
