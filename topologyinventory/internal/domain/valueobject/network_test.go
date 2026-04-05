package valueobject_test

import (
	"testing"

	"topologyinventory/internal/domain/valueobject"
)

func TestNewNetwork(t *testing.T) {
	address, _ := valueobject.NewIP("10.0.0.0")
	tests := []struct {
		name           string
		networkName    string
		cidr           int
		wantErr        error
		wantName       string
		wantStringRepr string
	}{
		{
			name:           "creates value object",
			networkName:    "backbone",
			cidr:           24,
			wantName:       "backbone",
			wantStringRepr: "Network {\n  address = IP {\n  address = 10.0.0.0\n  protocol = Protocol {\n  value = IPv4\n}\n}\n  name = backbone\n  cidr = 24\n}",
		},
		{
			name:        "allows empty name",
			networkName: "",
			cidr:        24,
			wantName:    "",
		},
		{
			name:        "rejects invalid cidr",
			networkName: "backbone",
			cidr:        33,
			wantErr:     valueobject.ErrInvalidCIDR,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			network, err := valueobject.NewNetwork(address, tt.networkName, tt.cidr)
			if err != tt.wantErr {
				t.Fatalf("expected err %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr != nil {
				return
			}

			if network.NetworkName != tt.wantName {
				t.Fatalf("expected name %q, got %q", tt.wantName, network.NetworkName)
			}

			if tt.wantStringRepr != "" && network.String() != tt.wantStringRepr {
				t.Fatalf("unexpected network string %q", network.String())
			}
		})
	}
}
