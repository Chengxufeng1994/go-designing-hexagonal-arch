package input_test

import (
	"errors"
	"testing"

	inputport "davivieira/internal/application/ports/input"
	"davivieira/internal/domain/entity"
	"davivieira/internal/domain/service"
	"davivieira/internal/domain/valueobject"
)

type stubRouterNetworkOutputPort struct {
	fetchedRouterID valueobject.RouterID
	fetchRouter     entity.Router
	fetchErr        error
	savedRouter     entity.Router
	saveErr         error
	saveCalls       int
}

func (s *stubRouterNetworkOutputPort) FetchRouterByID(
	routerID valueobject.RouterID,
) (entity.Router, error) {
	s.fetchedRouterID = routerID
	return s.fetchRouter, s.fetchErr
}

func (s *stubRouterNetworkOutputPort) PersistRouter(router entity.Router) error {
	s.savedRouter = router
	s.saveCalls++
	return s.saveErr
}

func TestRouterNetworkInputPort(t *testing.T) {
	fetchErr := errors.New("router not found")
	saveErr := errors.New("save failed")
	routerID, _ := valueobject.NewRouterID("11111111-1111-1111-1111-111111111111")
	edgeType, _ := valueobject.NewRouterType("EDGE")
	switchType, _ := valueobject.NewSwitchType("layer 2")
	switchID, _ := valueobject.NewSwitchID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	switchAddress, _ := valueobject.NewIP("192.168.0.10")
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

	tests := []struct {
		name          string
		outputPort    *stubRouterNetworkOutputPort
		routerID      valueobject.RouterID
		network       valueobject.Network
		wantErr       error
		wantSaveCalls int
		wantNetworks  int
	}{
		{
			name: "fetches router, delegates to operation, and saves result",
			outputPort: &stubRouterNetworkOutputPort{
				fetchRouter: routerWithOneNetwork,
			},
			routerID:      routerID,
			network:       newNetwork,
			wantSaveCalls: 1,
			wantNetworks:  2,
		},
		{
			name: "returns fetch error without saving",
			outputPort: &stubRouterNetworkOutputPort{
				fetchErr: fetchErr,
			},
			routerID:      routerID,
			network:       newNetwork,
			wantErr:       fetchErr,
			wantSaveCalls: 0,
		},
		{
			name: "returns domain error without saving",
			outputPort: &stubRouterNetworkOutputPort{
				fetchRouter: routerWithOneNetwork,
			},
			routerID:      routerID,
			network:       invalidCIDRNetwork,
			wantErr:       valueobject.ErrInvalidCIDR,
			wantSaveCalls: 0,
			wantNetworks:  1,
		},
		{
			name: "returns save error after operation succeeds",
			outputPort: &stubRouterNetworkOutputPort{
				fetchRouter: routerWithOneNetwork,
				saveErr:     saveErr,
			},
			routerID:      routerID,
			network:       newNetwork,
			wantErr:       saveErr,
			wantSaveCalls: 1,
			wantNetworks:  2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useCase := inputport.NewRouterNetworkInputPort(
				tt.outputPort,
				service.NetworkOperation{},
			)

			gotRouter, err := useCase.AddNetworkToRouter(tt.routerID, tt.network)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected err %v, got %v", tt.wantErr, err)
			}

			if tt.outputPort.fetchedRouterID != tt.routerID {
				t.Fatalf(
					"expected fetched router id %q, got %q",
					tt.routerID.String(),
					tt.outputPort.fetchedRouterID.String(),
				)
			}

			if tt.outputPort.saveCalls != tt.wantSaveCalls {
				t.Fatalf(
					"expected save calls %d, got %d",
					tt.wantSaveCalls,
					tt.outputPort.saveCalls,
				)
			}

			if tt.wantNetworks > 0 && len(gotRouter.RetrieveNetworks()) != tt.wantNetworks {
				t.Fatalf(
					"expected %d networks, got %d",
					tt.wantNetworks,
					len(gotRouter.RetrieveNetworks()),
				)
			}

			if tt.wantSaveCalls > 0 && tt.outputPort.savedRouter.RouterID.String() != gotRouter.RouterID.String() {
				t.Fatalf("expected persisted router to match returned router")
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
