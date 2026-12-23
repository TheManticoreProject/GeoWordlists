package utils

import (
	"testing"
)

func TestParseCoordinates(t *testing.T) {
	tests := []struct {
		name           string
		coordinates    string
		wantLatitude   float64
		wantLongitude  float64
		wantErr        bool
		expectedErrMsg string
	}{
		{
			name:          "Valid coordinates",
			coordinates:   "45.7589,-73.5797",
			wantLatitude:  45.7589,
			wantLongitude: -73.5797,
			wantErr:       false,
		},
		{
			name:          "Valid coordinates with spaces",
			coordinates:   " 45.7589 , -73.5797 ",
			wantLatitude:  45.7589,
			wantLongitude: -73.5797,
			wantErr:       false,
		},
		{
			name:          "Valid coordinates with parentheses",
			coordinates:   "(45.7589,-73.5797)",
			wantLatitude:  45.7589,
			wantLongitude: -73.5797,
			wantErr:       false,
		},
		{
			name:          "Valid coordinates at the limits",
			coordinates:   "-90,180",
			wantLatitude:  -90,
			wantLongitude: 180,
		},
		{
			name:           "Invalid format - missing longitude",
			coordinates:    "45.7589",
			wantErr:        true,
			expectedErrMsg: "invalid coordinates format",
		},
		{
			name:           "Invalid format - too many parts",
			coordinates:    "45.7589,-73.5797,12.345",
			wantErr:        true,
			expectedErrMsg: "invalid coordinates format",
		},
		{
			name:           "Invalid latitude",
			coordinates:    "invalid,-73.5797",
			wantErr:        true,
			expectedErrMsg: "invalid latitude format",
		},
		{
			name:           "Invalid longitude",
			coordinates:    "45.7589,invalid",
			wantErr:        true,
			expectedErrMsg: "invalid longitude format",
		},
		{
			name:           "Latitude out of range",
			coordinates:    "91,0",
			wantErr:        true,
			expectedErrMsg: "latitude must be between -90 and 90 degrees",
		},
		{
			name:           "Longitude out of range",
			coordinates:    "0,-181",
			wantErr:        true,
			expectedErrMsg: "longitude must be between -180 and 180 degrees",
		},
		{
			name:           "NaN latitude",
			coordinates:    "NaN,0",
			wantErr:        true,
			expectedErrMsg: "latitude must be between -90 and 90 degrees",
		},
		{
			name:           "Infinite longitude",
			coordinates:    "0,+Inf",
			wantErr:        true,
			expectedErrMsg: "longitude must be between -180 and 180 degrees",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotLatitude, gotLongitude, err := ParseCoordinates(tt.coordinates)

			if tt.wantErr {
				if err == nil {
					t.Errorf("ParseCoordinates() error = nil, wantErr %v", tt.wantErr)
					return
				}
				if err.Error() != tt.expectedErrMsg {
					t.Errorf("ParseCoordinates() error = %v, want %v", err, tt.expectedErrMsg)
				}
				return
			}

			if err != nil {
				t.Errorf("ParseCoordinates() unexpected error = %v", err)
				return
			}

			if gotLatitude != tt.wantLatitude {
				t.Errorf("ParseCoordinates() gotLatitude = %v, want %v", gotLatitude, tt.wantLatitude)
			}
			if gotLongitude != tt.wantLongitude {
				t.Errorf("ParseCoordinates() gotLongitude = %v, want %v", gotLongitude, tt.wantLongitude)
			}
		})
	}
}
