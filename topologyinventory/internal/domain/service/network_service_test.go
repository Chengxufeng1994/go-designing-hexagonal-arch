package service_test

import (
	"errors"
	"testing"

	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/service"
	"topologyinventory/internal/domain/valueobject"
)

func TestNetworkServiceCreateNewNetwork(t *testing.T) {
	routerID, _ := valueobject.NewID("11111111-1111-1111-1111-111111111111")
	existingNetwork := mustNetwork(t, "10.0.0.0", "backbone", 24)
	newNetwork := mustNetwork(t, "10.0.1.0", "branch", 24)
	invalidCIDRNetwork := mustNetwork(t, "10.0.7.0", "invalid", 7)

	tests := []struct {
		name            string
		router          entity.EdgeRouter
		network         valueobject.Network
		wantErr         error
		wantNetworkSize int
	}{
		{
			name:            "creates network when all specifications pass",
			router:          testEdgeRouterWithNetworks(t, routerID, []valueobject.Network{existingNetwork}),
			network:         newNetwork,
			wantNetworkSize: 2,
		},
		{
			name:            "returns error when address already exists",
			router:          testEdgeRouterWithNetworks(t, routerID, []valueobject.Network{existingNetwork}),
			network:         existingNetwork,
			wantErr:         service.ErrAddressAlreadyExists,
			wantNetworkSize: 1,
		},
		{
			name:            "returns invalid cidr when cidr is below minimum",
			router:          testEdgeRouterWithNetworks(t, routerID, []valueobject.Network{existingNetwork}),
			network:         invalidCIDRNetwork,
			wantErr:         valueobject.ErrInvalidCIDR,
			wantNetworkSize: 1,
		},
		{
			name: "returns error when amount spec fails",
			router: testEdgeRouterWithNetworks(t, routerID, []valueobject.Network{
				existingNetwork,
				newNetwork,
				mustNetwork(t, "10.0.2.0", "n2", 24),
				mustNetwork(t, "10.0.3.0", "n3", 24),
				mustNetwork(t, "10.0.4.0", "n4", 24),
				mustNetwork(t, "10.0.5.0", "n5", 24),
				mustNetwork(t, "10.0.6.0", "n6", 24),
			}),
			network:         mustNetwork(t, "10.0.8.0", "overflow", 24),
			wantErr:         service.ErrNetworkLimitReached,
			wantNetworkSize: 7,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotRouter, err := service.CreateNewNetwork(tt.router, tt.network)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected err %v, got %v", tt.wantErr, err)
			}

			networkSwitch := onlySwitch(t, gotRouter)

			if len(networkSwitch.SwitchNetworks) != tt.wantNetworkSize {
				t.Fatalf("expected %d networks, got %d", tt.wantNetworkSize, len(networkSwitch.SwitchNetworks))
			}
		})
	}
}

func testEdgeRouterWithNetworks(t *testing.T, routerID valueobject.ID, networks []valueobject.Network) entity.EdgeRouter {
	t.Helper()

	switchType, _ := valueobject.NewSwitchType("layer 2")
	switchID, _ := valueobject.NewID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	switchAddress, _ := valueobject.NewIP("192.168.0.10")

	return entity.NewEdgeRouter(
		routerID,
		serviceTestVendor(),
		serviceTestModel(),
		serviceTestIP(),
		serviceTestLocation(),
		map[valueobject.ID]entity.Switch{
			switchID: entity.NewSwitch(
				switchID,
				serviceTestVendor(),
				serviceTestModel(),
				switchAddress,
				serviceTestLocation(),
				switchType,
				networks,
			),
		},
	)
}

func onlySwitch(t *testing.T, router entity.EdgeRouter) entity.Switch {
	t.Helper()
	for _, networkSwitch := range router.Switches {
		return networkSwitch
	}

	t.Fatalf("expected one switch")
	return entity.Switch{}
}

func mustNetwork(t *testing.T, address, name string, cidr int) valueobject.Network {
	t.Helper()

	ip, err := valueobject.NewIP(address)
	if err != nil {
		t.Fatalf("NewIP() error = %v", err)
	}

	network, err := valueobject.NewNetwork(ip, name, cidr)
	if err != nil {
		t.Fatalf("NewNetwork() error = %v", err)
	}

	return network
}
