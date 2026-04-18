package rest_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
	rest "topologyinventory/internal/framework/adapters/input/rest"
)

func TestNetworkManagementAdapterMountRoutesRegistersRemove(t *testing.T) {
	r := chi.NewRouter()
	adapter := rest.NewNetworkManagementAdapter(fakeNetworkUseCase{}, fakeSwitchUseCase{})

	r.Route("/network", func(cr chi.Router) {
		adapter.MountRoutes(cr)
	})

	req := httptest.NewRequest(
		http.MethodDelete,
		"/network/test/from/11111111-1111-1111-1111-111111111111",
		nil,
	)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code == http.StatusNotFound {
		t.Fatal("expected route to be registered")
	}
}

func TestNetworkManagementAdapterAddRejectsInvalidCIDR(t *testing.T) {
	r := chi.NewRouter()
	adapter := rest.NewNetworkManagementAdapter(fakeNetworkUseCase{}, fakeSwitchUseCase{})

	r.Route("/network", func(cr chi.Router) {
		adapter.MountRoutes(cr)
	})

	req := httptest.NewRequest(
		http.MethodPost,
		"/network/add/11111111-1111-1111-1111-111111111111",
		bytes.NewBufferString(`{"networkAddress":"10.0.0.1","networkName":"test","networkCidr":"invalid"}`),
	)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestNetworkManagementAdapterAddNetworkToSwitchSuccess(t *testing.T) {
	r := chi.NewRouter()

	adapter := rest.NewNetworkManagementAdapter(
		fakeNetworkUseCase{
			addNetworkToSwitchFunc: func(network valueobject.Network, networkSwitch entity.Switch) (entity.Switch, error) {
				networkSwitch.SwitchNetworks = append(networkSwitch.SwitchNetworks, network)
				return networkSwitch, nil
			},
		},
		fakeSwitchUseCase{
			retrieveSwitchFunc: func(id valueobject.ID) (entity.Switch, error) {
				return entity.NewSwitch(
					id,
					mustID(t, "33333333-3333-3333-3333-333333333333"),
					valueobject.VendorCisco,
					valueobject.ModelXYZ0001,
					mustIP(t, "10.0.0.2"),
					valueobject.NewLocation("main", "taipei", "taiwan", 100, "tw", 25.04, 121.56),
					valueobject.SwitchTypeLayer2,
					nil,
				), nil
			},
		},
	)

	r.Route("/network", func(cr chi.Router) {
		adapter.MountRoutes(cr)
	})

	body := bytes.NewBufferString(`{
		"networkAddress":"10.0.1.0",
		"networkName":"office",
		"networkCidr":24
	}`)
	req := httptest.NewRequest(http.MethodPost, "/network/add/11111111-1111-1111-1111-111111111111", body)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var response map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if response["SwitchType"] != "LAYER 2" {
		t.Fatalf("expected switch type LAYER 2, got %v", response["SwitchType"])
	}
}
