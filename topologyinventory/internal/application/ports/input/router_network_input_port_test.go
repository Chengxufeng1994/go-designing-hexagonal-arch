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

func TestRouterNetworkInputPortNotificationBehavior(t *testing.T) {
	routerID, _ := valueobject.NewRouterID("ca23800e-9b5a-11eb-a8b3-0242ac130003")
	edgeType, _ := valueobject.NewRouterType("EDGE")
	switchType, _ := valueobject.NewSwitchType("layer 2")
	switchID, _ := valueobject.NewSwitchID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	switchAddress, _ := valueobject.NewIP("192.168.0.10")
	existingNetwork := mustNetwork(t, "10.0.0.0", "backbone", 24)
	newNetwork := mustNetwork(t, "20.0.0.0", "Marketing", 8)
	notifyErr := errors.New("notify failed")

	router := entity.NewRouter(edgeType, routerID)
	router.NetworkSwitch = entity.NewSwitch(
		switchType,
		switchID,
		[]valueobject.Network{existingNetwork},
		switchAddress,
	)

	t.Run("sends adding event after save succeeds", func(t *testing.T) {
		outputPort := &stubRouterNetworkOutputPort{fetchRouter: router}
		notifyPort := &stubNotifyEventOutputPort{}
		useCase := inputport.NewRouterNetworkInputPortWithNotify(
			outputPort,
			notifyPort,
			service.NetworkOperation{},
		)

		gotRouter, err := useCase.AddNetworkToRouter(routerID, newNetwork)
		if err != nil {
			t.Fatalf("AddNetworkToRouter() error = %v", err)
		}

		if len(gotRouter.RetrieveNetworks()) != 2 {
			t.Fatalf("expected 2 networks, got %d", len(gotRouter.RetrieveNetworks()))
		}

		if notifyPort.calls != 1 {
			t.Fatalf("expected 1 notify call, got %d", notifyPort.calls)
		}

		wantEvent := "Adding Marketing network to router ca23800e-9b5a-11eb-a8b3-0242ac130003"
		if notifyPort.events[0] != wantEvent {
			t.Fatalf("expected event %q, got %q", wantEvent, notifyPort.events[0])
		}
	})

	t.Run("does not send adding event when save fails", func(t *testing.T) {
		outputPort := &stubRouterNetworkOutputPort{
			fetchRouter: router,
			saveErr:     errors.New("save failed"),
		}
		notifyPort := &stubNotifyEventOutputPort{}
		useCase := inputport.NewRouterNetworkInputPortWithNotify(
			outputPort,
			notifyPort,
			service.NetworkOperation{},
		)

		_, err := useCase.AddNetworkToRouter(routerID, newNetwork)
		if err == nil {
			t.Fatalf("expected save error")
		}

		if notifyPort.calls != 0 {
			t.Fatalf("expected 0 notify calls, got %d", notifyPort.calls)
		}
	})

	t.Run("ignores notify error after add success", func(t *testing.T) {
		outputPort := &stubRouterNetworkOutputPort{fetchRouter: router}
		notifyPort := &stubNotifyEventOutputPort{err: notifyErr}
		useCase := inputport.NewRouterNetworkInputPortWithNotify(
			outputPort,
			notifyPort,
			service.NetworkOperation{},
		)

		_, err := useCase.AddNetworkToRouter(routerID, newNetwork)
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}

		if notifyPort.calls != 1 {
			t.Fatalf("expected 1 notify call, got %d", notifyPort.calls)
		}
	})

	t.Run("sends retrieving event after fetch succeeds", func(t *testing.T) {
		outputPort := &stubRouterNetworkOutputPort{fetchRouter: router}
		notifyPort := &stubNotifyEventOutputPort{}
		useCase := inputport.NewRouterNetworkInputPortWithNotify(
			outputPort,
			notifyPort,
			service.NetworkOperation{},
		)

		gotRouter, err := useCase.GetRouter(routerID)
		if err != nil {
			t.Fatalf("GetRouter() error = %v", err)
		}

		if gotRouter.RouterID.String() != routerID.String() {
			t.Fatalf("expected router id %q, got %q", routerID.String(), gotRouter.RouterID.String())
		}

		if notifyPort.calls != 1 {
			t.Fatalf("expected 1 notify call, got %d", notifyPort.calls)
		}

		wantEvent := "Retrieving router ID ca23800e-9b5a-11eb-a8b3-0242ac130003"
		if notifyPort.events[0] != wantEvent {
			t.Fatalf("expected event %q, got %q", wantEvent, notifyPort.events[0])
		}
	})

	t.Run("does not send retrieving event when fetch fails", func(t *testing.T) {
		outputPort := &stubRouterNetworkOutputPort{fetchErr: errors.New("fetch failed")}
		notifyPort := &stubNotifyEventOutputPort{}
		useCase := inputport.NewRouterNetworkInputPortWithNotify(
			outputPort,
			notifyPort,
			service.NetworkOperation{},
		)

		_, err := useCase.GetRouter(routerID)
		if err == nil {
			t.Fatalf("expected fetch error")
		}

		if notifyPort.calls != 0 {
			t.Fatalf("expected 0 notify calls, got %d", notifyPort.calls)
		}
	})

	t.Run("ignores notify error after get success", func(t *testing.T) {
		outputPort := &stubRouterNetworkOutputPort{fetchRouter: router}
		notifyPort := &stubNotifyEventOutputPort{err: notifyErr}
		useCase := inputport.NewRouterNetworkInputPortWithNotify(
			outputPort,
			notifyPort,
			service.NetworkOperation{},
		)

		_, err := useCase.GetRouter(routerID)
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}

		if notifyPort.calls != 1 {
			t.Fatalf("expected 1 notify call, got %d", notifyPort.calls)
		}
	})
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
