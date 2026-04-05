package rest_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
	adapterrest "topologyinventory/internal/framework/adapters/input/rest"
)

type stubRouterNetworkUseCase struct {
	capturedRouterID valueobject.ID
	capturedNetwork  valueobject.Network
	router           entity.EdgeRouter
	err              error
}

func (s *stubRouterNetworkUseCase) AddNetworkToRouter(
	routerID valueobject.ID,
	network valueobject.Network,
) (entity.EdgeRouter, error) {
	s.capturedRouterID = routerID
	s.capturedNetwork = network
	return s.router, s.err
}

func (s *stubRouterNetworkUseCase) GetRouter(
	routerID valueobject.ID,
) (entity.EdgeRouter, error) {
	s.capturedRouterID = routerID
	return s.router, s.err
}

func TestRouterNetworkRESTAdapterHandler(t *testing.T) {
	routerID, _ := valueobject.NewID("ca23800e-9b5a-11eb-a8b3-0242ac130003")
	useCase := &stubRouterNetworkUseCase{
		router: entity.NewEdgeRouter(
			routerID,
			restTestVendor(),
			restTestModel(),
			restTestIP(),
			restTestLocation(),
			map[valueobject.ID]entity.Switch{},
		),
	}

	adapter := adapterrest.NewRouterNetworkRESTAdapter(useCase)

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

	if useCase.capturedRouterID.String() != "ca23800e-9b5a-11eb-a8b3-0242ac130003" {
		t.Fatalf("unexpected router id %q", useCase.capturedRouterID.String())
	}

	if useCase.capturedNetwork.NetworkAddress.Value() != "20.0.0.0" {
		t.Fatalf("unexpected network address %q", useCase.capturedNetwork.NetworkAddress.Value())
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
	useCase := &stubRouterNetworkUseCase{}
	adapter := adapterrest.NewRouterNetworkRESTAdapter(useCase)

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
	useCase := &stubRouterNetworkUseCase{
		router: entity.NewEdgeRouter(
			routerID,
			restTestVendor(),
			restTestModel(),
			restTestIP(),
			restTestLocation(),
			map[valueobject.ID]entity.Switch{},
		),
	}

	adapter := adapterrest.NewRouterNetworkRESTAdapter(useCase)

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

	if useCase.capturedRouterID.String() != "ca23800e-9b5a-11eb-a8b3-0242ac130003" {
		t.Fatalf("unexpected router id %q", useCase.capturedRouterID.String())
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
