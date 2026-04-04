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
			name: "copies networks and exposes getters",
			assert: func(t *testing.T) {
				switchType, _ := valueobject.NewSwitchType("layer 2")
				switchID, _ := valueobject.NewSwitchID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
				address, _ := valueobject.NewIP("192.168.0.10")
				networkAddress, _ := valueobject.NewIP("10.0.0.0")
				network, _ := valueobject.NewNetwork(networkAddress, "backbone", 24)
				networks := []valueobject.Network{network}

				sw := entity.NewSwitch(switchType, switchID, networks, address)
				networks = append(networks, network)

				if sw.GetSwitchType().Value() != "LAYER 2" {
					t.Fatalf("expected switch type LAYER 2, got %q", sw.GetSwitchType().Value())
				}

				if sw.GetSwitchID().String() != "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa" {
					t.Fatalf("unexpected switch id %q", sw.GetSwitchID().String())
				}

				if sw.GetAddress().Value() != "192.168.0.10" {
					t.Fatalf("expected address 192.168.0.10, got %q", sw.GetAddress().Value())
				}

				if len(sw.GetNetworks()) != 1 {
					t.Fatalf("expected copied networks length 1, got %d", len(sw.GetNetworks()))
				}
			},
		},
		{
			name: "get networks returns copy",
			assert: func(t *testing.T) {
				switchType, _ := valueobject.NewSwitchType("layer 2")
				switchID, _ := valueobject.NewSwitchID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
				address, _ := valueobject.NewIP("192.168.0.10")
				networkAddress, _ := valueobject.NewIP("10.0.0.0")
				network, _ := valueobject.NewNetwork(networkAddress, "backbone", 24)

				sw := entity.NewSwitch(
					switchType,
					switchID,
					[]valueobject.Network{network},
					address,
				)

				retrieved := sw.GetNetworks()
				retrieved = append(retrieved, network)

				if len(sw.GetNetworks()) != 1 {
					t.Fatalf("expected original networks length 1, got %d", len(sw.GetNetworks()))
				}
			},
		},
		{
			name: "add network returns new switch with router networks plus new network",
			assert: func(t *testing.T) {
				switchType, _ := valueobject.NewSwitchType("layer 2")
				switchID, _ := valueobject.NewSwitchID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
				address, _ := valueobject.NewIP("192.168.0.10")
				existingNetworkAddress, _ := valueobject.NewIP("10.0.0.0")
				existingNetwork, _ := valueobject.NewNetwork(existingNetworkAddress, "backbone", 24)
				newNetworkAddress, _ := valueobject.NewIP("10.0.1.0")
				newNetwork, _ := valueobject.NewNetwork(newNetworkAddress, "branch", 24)
				routerType, _ := valueobject.NewRouterType("EDGE")
				routerID, _ := valueobject.NewRouterID("11111111-1111-1111-1111-111111111111")
				router := entity.NewRouter(routerType, routerID)
				router.NetworkSwitch = entity.NewSwitch(
					switchType,
					switchID,
					[]valueobject.Network{existingNetwork},
					address,
				)

				sw := entity.NewSwitch(switchType, switchID, []valueobject.Network{}, address)

				updated := sw.AddNetwork(newNetwork, router)

				if len(updated.GetNetworks()) != 2 {
					t.Fatalf("expected 2 networks, got %d", len(updated.GetNetworks()))
				}

				if updated.GetNetworks()[0].String() != "Network {\n  address = IP {\n  address = 10.0.0.0\n  protocol = Protocol {\n  value = IPv4\n}\n}\n  name = backbone\n  cidr = 24\n}" {
					t.Fatalf("unexpected first network %q", updated.GetNetworks()[0].String())
				}

				if updated.GetNetworks()[1].String() != "Network {\n  address = IP {\n  address = 10.0.1.0\n  protocol = Protocol {\n  value = IPv4\n}\n}\n  name = branch\n  cidr = 24\n}" {
					t.Fatalf("unexpected second network %q", updated.GetNetworks()[1].String())
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, tt.assert)
	}
}
