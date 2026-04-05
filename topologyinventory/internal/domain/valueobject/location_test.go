package valueobject_test

import (
	"testing"

	"topologyinventory/internal/domain/valueobject"
)

func TestNewLocation(t *testing.T) {
	tests := []struct {
		name      string
		address   string
		city      string
		state     string
		zipCode   int
		country   string
		latitude  float32
		longitude float32
	}{
		{
			name:      "creates valid location",
			address:   "1 Main St",
			city:      "Taipei",
			state:     "Taipei",
			zipCode:   100,
			country:   "Taiwan",
			latitude:  25.0330,
			longitude: 121.5654,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			location := valueobject.NewLocation(
				tt.address,
				tt.city,
				tt.state,
				tt.zipCode,
				tt.country,
				tt.latitude,
				tt.longitude,
			)

			if location.Address != tt.address {
				t.Fatalf("expected address %q, got %q", tt.address, location.Address)
			}

			if !location.Equal(location) {
				t.Fatalf("expected location to equal itself")
			}
		})
	}
}
