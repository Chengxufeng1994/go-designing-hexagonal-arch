package rest_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
	adapterrest "topologyinventory/internal/framework/adapters/input/rest"
)

type stubEdgeRouterStore struct {
	capturedRouterID valueobject.ID
	persistedRouter  entity.EdgeRouter
	router           entity.EdgeRouter
	fetchErr         error
	persistErr       error
}

func (s *stubEdgeRouterStore) FetchRouterByID(
	routerID valueobject.ID,
) (entity.EdgeRouter, error) {
	s.capturedRouterID = routerID
	return s.router, s.fetchErr
}

func (s *stubEdgeRouterStore) PersistRouter(router entity.EdgeRouter) error {
	s.persistedRouter = router
	return s.persistErr
}

type stubNetworkManagementUseCase struct {
	capturedAddress valueobject.IP
	capturedName    string
	capturedCIDR    int
	createErr       error
}

func (s *stubNetworkManagementUseCase) CreateNetwork(
	networkAddress valueobject.IP,
	networkName string,
	networkCIDR int,
) (valueobject.Network, error) {
	s.capturedAddress = networkAddress
	s.capturedName = networkName
	s.capturedCIDR = networkCIDR
	if s.createErr != nil {
		return valueobject.Network{}, s.createErr
	}

	return valueobject.NewNetwork(networkAddress, networkName, networkCIDR)
}

func (s *stubNetworkManagementUseCase) AddNetworkToSwitch(
	network valueobject.Network,
	networkSwitch entity.Switch,
) entity.Switch {
	networkSwitch.AddNetworkToSwitch(network)
	return networkSwitch
}

func (s *stubNetworkManagementUseCase) RemoveNetworkFromSwitch(
	network valueobject.Network,
	networkSwitch entity.Switch,
) entity.Switch {
	networkSwitch.RemoveNetworkFromSwitch(network)
	return networkSwitch
}

func TestRouterNetworkRESTAdapterHandler(t *testing.T) {
	routerID, _ := valueobject.NewID("ca23800e-9b5a-11eb-a8b3-0242ac130003")
	switchID, _ := valueobject.NewID("aaaaaaaa-1111-1111-1111-111111111111")
	networkSwitch := entity.NewSwitch(
		switchID,
		restTestVendor(),
		restTestModel(),
		restTestIP(),
		restTestLocation(),
		valueobject.SwitchTypeLayer2,
		nil,
	)
	store := &stubEdgeRouterStore{
		router: entity.NewEdgeRouter(
			routerID,
			restTestVendor(),
			restTestModel(),
			restTestIP(),
			restTestLocation(),
			map[valueobject.ID]entity.Switch{switchID: networkSwitch},
		),
	}
	networkManagementUseCase := &stubNetworkManagementUseCase{}

	adapter := adapterrest.NewRouterNetworkRESTAdapter(store, networkManagementUseCase, nil)

	req := httptest.NewRequest(
		http.MethodPost,
		"/network/add?routerId=ca23800e-9b5a-11eb-a8b3-0242ac130003&address=20.0.0.0&name=Marketing&cidr=8",
		nil,
	)
	recorder := httptest.NewRecorder()

	adapter.HandleAddNetwork(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	if store.capturedRouterID.String() != "ca23800e-9b5a-11eb-a8b3-0242ac130003" {
		t.Fatalf("unexpected router id %q", store.capturedRouterID.String())
	}

	if networkManagementUseCase.capturedAddress.Value() != "20.0.0.0" {
		t.Fatalf("unexpected network address %q", networkManagementUseCase.capturedAddress.Value())
	}

	if networkManagementUseCase.capturedName != "Marketing" {
		t.Fatalf("unexpected network name %q", networkManagementUseCase.capturedName)
	}

	if networkManagementUseCase.capturedCIDR != 8 {
		t.Fatalf("unexpected cidr %d", networkManagementUseCase.capturedCIDR)
	}

	if len(store.persistedRouter.Switches[switchID].SwitchNetworks) != 1 {
		t.Fatalf("expected persisted router to contain added network")
	}

	var response struct {
		RouterID string `json:"routerId"`
	}

	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if response.RouterID != "ca23800e-9b5a-11eb-a8b3-0242ac130003" {
		t.Fatalf("unexpected response router id %q", response.RouterID)
	}
}

func TestRouterNetworkRESTAdapterHandlerInvalidCIDR(t *testing.T) {
	adapter := adapterrest.NewRouterNetworkRESTAdapter(
		&stubEdgeRouterStore{},
		&stubNetworkManagementUseCase{},
		nil,
	)

	req := httptest.NewRequest(
		http.MethodPost,
		"/network/add?routerId=ca23800e-9b5a-11eb-a8b3-0242ac130003&address=20.0.0.0&name=Marketing&cidr=bad",
		nil,
	)
	recorder := httptest.NewRecorder()

	adapter.HandleAddNetwork(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}

func TestRouterNetworkRESTAdapterHandleGetRouter(t *testing.T) {
	routerID, _ := valueobject.NewID("ca23800e-9b5a-11eb-a8b3-0242ac130003")
	store := &stubEdgeRouterStore{
		router: entity.NewEdgeRouter(
			routerID,
			restTestVendor(),
			restTestModel(),
			restTestIP(),
			restTestLocation(),
			map[valueobject.ID]entity.Switch{},
		),
	}

	adapter := adapterrest.NewRouterNetworkRESTAdapter(
		store,
		&stubNetworkManagementUseCase{},
		nil,
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/network/get?routerId=ca23800e-9b5a-11eb-a8b3-0242ac130003",
		nil,
	)
	recorder := httptest.NewRecorder()

	adapter.HandleGetRouter(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	if store.capturedRouterID.String() != "ca23800e-9b5a-11eb-a8b3-0242ac130003" {
		t.Fatalf("unexpected router id %q", store.capturedRouterID.String())
	}

	var response struct {
		RouterID string `json:"routerId"`
	}

	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if response.RouterID != "ca23800e-9b5a-11eb-a8b3-0242ac130003" {
		t.Fatalf("unexpected response router id %q", response.RouterID)
	}
}

func TestRouterNetworkRESTAdapterPropagatesCreateNetworkError(t *testing.T) {
	routerID, _ := valueobject.NewID("ca23800e-9b5a-11eb-a8b3-0242ac130003")
	switchID, _ := valueobject.NewID("aaaaaaaa-1111-1111-1111-111111111111")
	store := &stubEdgeRouterStore{
		router: entity.NewEdgeRouter(
			routerID,
			restTestVendor(),
			restTestModel(),
			restTestIP(),
			restTestLocation(),
			map[valueobject.ID]entity.Switch{
				switchID: entity.NewSwitch(
					switchID,
					restTestVendor(),
					restTestModel(),
					restTestIP(),
					restTestLocation(),
					valueobject.SwitchTypeLayer2,
					nil,
				),
			},
		),
	}
	adapter := adapterrest.NewRouterNetworkRESTAdapter(
		store,
		&stubNetworkManagementUseCase{createErr: errors.New("boom")},
		nil,
	)

	req := httptest.NewRequest(
		http.MethodPost,
		"/network/add?routerId=ca23800e-9b5a-11eb-a8b3-0242ac130003&address=20.0.0.0&name=Marketing&cidr=8",
		nil,
	)
	recorder := httptest.NewRecorder()

	adapter.HandleAddNetwork(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}
