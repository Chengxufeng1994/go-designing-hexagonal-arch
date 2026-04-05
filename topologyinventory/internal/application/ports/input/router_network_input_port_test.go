package input_test

import (
	"errors"
	"testing"

	inputport "topologyinventory/internal/application/ports/input"
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/service"
	"topologyinventory/internal/domain/valueobject"
)

type stubRouterNetworkOutputPort struct {
	fetchedRouterID valueobject.ID
	fetchRouter     entity.EdgeRouter
	fetchErr        error
	savedRouter     entity.EdgeRouter
	saveErr         error
	saveCalls       int
}

func (s *stubRouterNetworkOutputPort) FetchRouterByID(
	routerID valueobject.ID,
) (entity.EdgeRouter, error) {
	s.fetchedRouterID = routerID
	return s.fetchRouter, s.fetchErr
}

func (s *stubRouterNetworkOutputPort) PersistRouter(router entity.EdgeRouter) error {
	s.savedRouter = router
	s.saveCalls++
	return s.saveErr
}

type stubNotifyEventOutputPort struct {
	events []string
	err    error
	calls  int
}

func (s *stubNotifyEventOutputPort) SendEvent(event string) error {
	s.calls++
	s.events = append(s.events, event)
	return s.err
}

func TestRouterNetworkInputPort(t *testing.T) {
	fetchErr := errors.New("router not found")
	saveErr := errors.New("save failed")
	routerID, _ := valueobject.NewID("11111111-1111-1111-1111-111111111111")
	existingNetwork := mustNetwork(t, "10.0.0.0", "backbone", 24)
	newNetwork := mustNetwork(t, "10.0.1.0", "branch", 24)
	invalidCIDRNetwork := mustNetwork(t, "10.0.7.0", "invalid", 7)

	routerWithOneNetwork := testEdgeRouterWithNetworks(t, routerID, []valueobject.Network{existingNetwork})
	routerWithManyNetworks := testEdgeRouterWithNetworks(t, routerID, []valueobject.Network{
		existingNetwork,
		newNetwork,
		mustNetwork(t, "10.0.2.0", "n2", 24),
		mustNetwork(t, "10.0.3.0", "n3", 24),
		mustNetwork(t, "10.0.4.0", "n4", 24),
		mustNetwork(t, "10.0.5.0", "n5", 24),
		mustNetwork(t, "10.0.6.0", "n6", 24),
	})

	tests := []struct {
		name          string
		outputPort    func() *stubRouterNetworkOutputPort
		routerID      valueobject.ID
		network       valueobject.Network
		wantErr       error
		wantSaveCalls int
		wantNetworks  int
	}{
		{
			name: "fetches router, delegates to service, and saves result",
			outputPort: func() *stubRouterNetworkOutputPort {
				return &stubRouterNetworkOutputPort{
					fetchRouter: routerWithOneNetwork,
				}
			},
			routerID:      routerID,
			network:       newNetwork,
			wantSaveCalls: 1,
			wantNetworks:  2,
		},
		{
			name: "returns fetch error without saving",
			outputPort: func() *stubRouterNetworkOutputPort {
				return &stubRouterNetworkOutputPort{
					fetchErr: fetchErr,
				}
			},
			routerID:      routerID,
			network:       newNetwork,
			wantErr:       fetchErr,
			wantSaveCalls: 0,
		},
		{
			name: "returns domain error without saving",
			outputPort: func() *stubRouterNetworkOutputPort {
				return &stubRouterNetworkOutputPort{
					fetchRouter: testEdgeRouterWithNetworks(t, routerID, []valueobject.Network{existingNetwork}),
				}
			},
			routerID:      routerID,
			network:       invalidCIDRNetwork,
			wantErr:       valueobject.ErrInvalidCIDR,
			wantSaveCalls: 0,
			wantNetworks:  1,
		},
		{
			name: "returns save error after service succeeds",
			outputPort: func() *stubRouterNetworkOutputPort {
				return &stubRouterNetworkOutputPort{
					fetchRouter: testEdgeRouterWithNetworks(t, routerID, []valueobject.Network{existingNetwork}),
					saveErr:     saveErr,
				}
			},
			routerID:      routerID,
			network:       newNetwork,
			wantErr:       saveErr,
			wantSaveCalls: 1,
			wantNetworks:  2,
		},
		{
			name: "returns domain error when amount spec fails",
			outputPort: func() *stubRouterNetworkOutputPort {
				return &stubRouterNetworkOutputPort{
					fetchRouter: routerWithManyNetworks,
				}
			},
			routerID:      routerID,
			network:       mustNetwork(t, "10.0.8.0", "overflow", 24),
			wantErr:       service.ErrNetworkLimitReached,
			wantSaveCalls: 0,
			wantNetworks:  7,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outputPort := tt.outputPort()
			useCase := inputport.NewRouterNetworkInputPort(outputPort)

			gotRouter, err := useCase.AddNetworkToRouter(tt.routerID, tt.network)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected err %v, got %v", tt.wantErr, err)
			}

			if outputPort.fetchedRouterID != tt.routerID {
				t.Fatalf("expected fetched router id %q, got %q", tt.routerID.String(), outputPort.fetchedRouterID.String())
			}

			if outputPort.saveCalls != tt.wantSaveCalls {
				t.Fatalf("expected save calls %d, got %d", tt.wantSaveCalls, outputPort.saveCalls)
			}

			if tt.wantNetworks > 0 {
				networkSwitch := onlySwitch(t, gotRouter)

				if len(networkSwitch.SwitchNetworks) != tt.wantNetworks {
					t.Fatalf("expected %d networks, got %d", tt.wantNetworks, len(networkSwitch.SwitchNetworks))
				}
			}

			if tt.wantSaveCalls > 0 && outputPort.savedRouter.ID.String() != gotRouter.ID.String() {
				t.Fatalf("expected persisted router to match returned router")
			}
		})
	}
}

func TestRouterNetworkInputPortNotificationBehavior(t *testing.T) {
	routerID, _ := valueobject.NewID("ca23800e-9b5a-11eb-a8b3-0242ac130003")
	existingNetwork := mustNetwork(t, "10.0.0.0", "backbone", 24)
	newNetwork := mustNetwork(t, "20.0.0.0", "Marketing", 8)
	notifyErr := errors.New("notify failed")
	t.Run("sends adding event after save succeeds", func(t *testing.T) {
		router := testEdgeRouterWithNetworks(t, routerID, []valueobject.Network{existingNetwork})
		outputPort := &stubRouterNetworkOutputPort{fetchRouter: router}
		notifyPort := &stubNotifyEventOutputPort{}
		useCase := inputport.NewRouterNetworkInputPortWithNotify(outputPort, notifyPort)

		gotRouter, err := useCase.AddNetworkToRouter(routerID, newNetwork)
		if err != nil {
			t.Fatalf("AddNetworkToRouter() error = %v", err)
		}

		networkSwitch := onlySwitch(t, gotRouter)
		if len(networkSwitch.SwitchNetworks) != 2 {
			t.Fatalf("expected 2 networks on primary switch")
		}

		if notifyPort.calls != 1 {
			t.Fatalf("expected 1 notify call, got %d", notifyPort.calls)
		}
	})

	t.Run("does not send adding event when save fails", func(t *testing.T) {
		router := testEdgeRouterWithNetworks(t, routerID, []valueobject.Network{existingNetwork})
		outputPort := &stubRouterNetworkOutputPort{fetchRouter: router, saveErr: errors.New("save failed")}
		notifyPort := &stubNotifyEventOutputPort{}
		useCase := inputport.NewRouterNetworkInputPortWithNotify(outputPort, notifyPort)

		_, err := useCase.AddNetworkToRouter(routerID, newNetwork)
		if err == nil {
			t.Fatalf("expected save error")
		}

		if notifyPort.calls != 0 {
			t.Fatalf("expected 0 notify calls, got %d", notifyPort.calls)
		}
	})

	t.Run("ignores notify error after add success", func(t *testing.T) {
		router := testEdgeRouterWithNetworks(t, routerID, []valueobject.Network{existingNetwork})
		outputPort := &stubRouterNetworkOutputPort{fetchRouter: router}
		notifyPort := &stubNotifyEventOutputPort{err: notifyErr}
		useCase := inputport.NewRouterNetworkInputPortWithNotify(outputPort, notifyPort)

		if _, err := useCase.AddNetworkToRouter(routerID, newNetwork); err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}

		if notifyPort.calls != 1 {
			t.Fatalf("expected 1 notify call, got %d", notifyPort.calls)
		}
	})

	t.Run("sends retrieving event after fetch succeeds", func(t *testing.T) {
		router := testEdgeRouterWithNetworks(t, routerID, []valueobject.Network{existingNetwork})
		outputPort := &stubRouterNetworkOutputPort{fetchRouter: router}
		notifyPort := &stubNotifyEventOutputPort{}
		useCase := inputport.NewRouterNetworkInputPortWithNotify(outputPort, notifyPort)

		gotRouter, err := useCase.GetRouter(routerID)
		if err != nil {
			t.Fatalf("GetRouter() error = %v", err)
		}

		if gotRouter.ID.String() != routerID.String() {
			t.Fatalf("expected router id %q, got %q", routerID.String(), gotRouter.ID.String())
		}

		if notifyPort.calls != 1 {
			t.Fatalf("expected 1 notify call, got %d", notifyPort.calls)
		}
	})
}

func testEdgeRouterWithNetworks(t *testing.T, routerID valueobject.ID, networks []valueobject.Network) entity.EdgeRouter {
	t.Helper()

	switchType, _ := valueobject.NewSwitchType("layer 2")
	switchID, _ := valueobject.NewID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	switchAddress, _ := valueobject.NewIP("192.168.0.10")

	return entity.NewEdgeRouter(
		routerID,
		inputTestVendor(),
		inputTestModel(),
		inputTestIP(),
		inputTestLocation(),
		map[valueobject.ID]entity.Switch{
			switchID: entity.NewSwitch(
				switchID,
				inputTestVendor(),
				inputTestModel(),
				switchAddress,
				inputTestLocation(),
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
