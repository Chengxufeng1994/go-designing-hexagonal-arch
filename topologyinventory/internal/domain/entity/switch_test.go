package entity_test

import (
	"testing"

	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

func TestSwitch(t *testing.T) {
	tests := []struct {
		name   string
		assert func(t *testing.T)
	}{
		{
			name: "copies networks and exposes fields",
			assert: func(t *testing.T) {
				switchType, _ := valueobject.NewSwitchType("layer 2")
				switchID, _ := valueobject.NewID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
				address, _ := valueobject.NewIP("192.168.0.10")
				networkAddress, _ := valueobject.NewIP("10.0.0.0")
				network, _ := valueobject.NewNetwork(networkAddress, "backbone", 24)
				networks := []valueobject.Network{network}

				sw := entity.NewSwitch(switchID, valueobject.Vendor(""), valueobject.Model(""), address, valueobject.Location{}, switchType, networks)
				networks = append(networks, network)

				if sw.SwitchType.Value() != "LAYER 2" {
					t.Fatalf("expected switch type LAYER 2, got %q", sw.SwitchType.Value())
				}

				if sw.ID.String() != "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa" {
					t.Fatalf("unexpected switch id %q", sw.ID.String())
				}

				if sw.IP.Value() != "192.168.0.10" {
					t.Fatalf("expected address 192.168.0.10, got %q", sw.IP.Value())
				}

				if len(sw.SwitchNetworks) != 1 {
					t.Fatalf("expected copied networks length 1, got %d", len(sw.SwitchNetworks))
				}
			},
		},
		{
			name: "add network returns new switch with router networks plus new network",
			assert: func(t *testing.T) {
				switchType, _ := valueobject.NewSwitchType("layer 2")
				switchID, _ := valueobject.NewID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
				address, _ := valueobject.NewIP("192.168.0.10")
				existingNetworkAddress, _ := valueobject.NewIP("10.0.0.0")
				existingNetwork, _ := valueobject.NewNetwork(existingNetworkAddress, "backbone", 24)
				newNetworkAddress, _ := valueobject.NewIP("10.0.1.0")
				newNetwork, _ := valueobject.NewNetwork(newNetworkAddress, "branch", 24)
				sw := entity.NewSwitch(
					switchID,
					entityTestVendor(),
					entityTestModel(),
					address,
					entityTestLocation(),
					switchType,
					[]valueobject.Network{existingNetwork},
				)

				ok := sw.AddNetworkToSwitch(newNetwork)
				if !ok {
					t.Fatalf("expected add network to return true")
				}

				if len(sw.SwitchNetworks) != 2 {
					t.Fatalf("expected 2 networks, got %d", len(sw.SwitchNetworks))
				}

				if sw.SwitchNetworks[0].String() != "Network {\n  address = IP {\n  address = 10.0.0.0\n  protocol = Protocol {\n  value = IPv4\n}\n}\n  name = backbone\n  cidr = 24\n}" {
					t.Fatalf("unexpected first network %q", sw.SwitchNetworks[0].String())
				}

				if sw.SwitchNetworks[1].String() != "Network {\n  address = IP {\n  address = 10.0.1.0\n  protocol = Protocol {\n  value = IPv4\n}\n}\n  name = branch\n  cidr = 24\n}" {
					t.Fatalf("unexpected second network %q", sw.SwitchNetworks[1].String())
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, tt.assert)
	}
}
