package service_test

import (
	"errors"
	"testing"

	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/service"
	"topologyinventory/internal/domain/valueobject"
)

func TestNetworkOperationCreateNewNetwork(t *testing.T) {
	edgeType, _ := valueobject.NewRouterType("EDGE")
	switchType, _ := valueobject.NewSwitchType("layer 2")
	switchID, _ := valueobject.NewSwitchID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	switchAddress, _ := valueobject.NewIP("192.168.0.10")
	routerID, _ := valueobject.NewRouterID("11111111-1111-1111-1111-111111111111")
	existingNetwork := mustNetwork(t, "10.0.0.0", "backbone", 24)
	newNetwork := mustNetwork(t, "10.0.1.0", "branch", 24)
	invalidCIDRNetwork := mustNetwork(t, "10.0.7.0", "invalid", 7)

	routerWithOneNetwork := entity.NewRouter(edgeType, routerID)
	routerWithOneNetwork.NetworkSwitch = entity.NewSwitch(
		switchType,
		switchID,
		[]valueobject.Network{existingNetwork},
		switchAddress,
	)

	routerWithManyNetworks := entity.NewRouter(edgeType, routerID)
	routerWithManyNetworks.NetworkSwitch = entity.NewSwitch(
		switchType,
		switchID,
		[]valueobject.Network{
			existingNetwork,
			newNetwork,
			mustNetwork(t, "10.0.2.0", "n2", 24),
			mustNetwork(t, "10.0.3.0", "n3", 24),
			mustNetwork(t, "10.0.4.0", "n4", 24),
			mustNetwork(t, "10.0.5.0", "n5", 24),
			mustNetwork(t, "10.0.6.0", "n6", 24),
		},
		switchAddress,
	)

	tests := []struct {
		name            string
		router          entity.Router
		network         valueobject.Network
		wantErr         error
		wantNetworkSize int
	}{
		{
			name:            "creates network when all specifications pass",
			router:          routerWithOneNetwork,
			network:         newNetwork,
			wantNetworkSize: 2,
		},
		{
			name:            "returns error when address already exists",
			router:          routerWithOneNetwork,
			network:         existingNetwork,
			wantErr:         service.ErrAddressAlreadyExists,
			wantNetworkSize: 1,
		},
		{
			name:            "returns invalid cidr when cidr is below minimum",
			router:          routerWithOneNetwork,
			network:         invalidCIDRNetwork,
			wantErr:         valueobject.ErrInvalidCIDR,
			wantNetworkSize: 1,
		},
		{
			name:            "returns unchanged router when amount spec fails",
			router:          routerWithManyNetworks,
			network:         mustNetwork(t, "10.0.8.0", "overflow", 24),
			wantNetworkSize: 7,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			operation := service.NetworkOperation{}

			gotRouter, err := operation.CreateNewNetwork(tt.router, tt.network)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected err %v, got %v", tt.wantErr, err)
			}

			if len(gotRouter.RetrieveNetworks()) != tt.wantNetworkSize {
				t.Fatalf(
					"expected %d networks, got %d",
					tt.wantNetworkSize,
					len(gotRouter.RetrieveNetworks()),
				)
			}
		})
	}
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
