package utils_test

import (
	"math"
	"testing"

	"github.com/TheManticoreProject/GeoWordlists/core/utils"
)

func TestHaversineDistance(t *testing.T) {
	const toleranceMeters = 5

	tests := []struct {
		name        string
		origin      [2]float64
		destination [2]float64
		wantMeters  float64
	}{
		{
			name:        "Paris to London",
			origin:      [2]float64{48.8566, 2.3522},  // Paris
			destination: [2]float64{51.5074, -0.1278}, // London
			wantMeters:  343560,
		},
		{
			name:        "New York to Los Angeles",
			origin:      [2]float64{40.7128, -74.0060},  // New York
			destination: [2]float64{34.0522, -118.2437}, // Los Angeles
			wantMeters:  3935750,
		},
		{
			name:        "New York to Paris",
			origin:      [2]float64{40.7128, -74.0060}, // New York
			destination: [2]float64{48.8566, 2.3522},   // Paris
			wantMeters:  5837250,
		},
		{
			name:        "Same point",
			origin:      [2]float64{0.0, 0.0},
			destination: [2]float64{0.0, 0.0},
			wantMeters:  0,
		},
		{
			name:        "Antipodes",
			origin:      [2]float64{0.0, 0.0},
			destination: [2]float64{0.0, 180.0},
			wantMeters:  20015120,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := utils.HaversineDistance(tt.origin, tt.destination)
			if math.IsNaN(got) || math.Abs(got-tt.wantMeters) > toleranceMeters {
				t.Errorf("HaversineDistance() = %v m, want %v m within %d m", got, tt.wantMeters, toleranceMeters)
			}
		})
	}
}
