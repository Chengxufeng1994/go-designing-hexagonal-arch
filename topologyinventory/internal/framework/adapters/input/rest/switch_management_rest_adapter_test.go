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

func TestSwitchManagementAdapterMountRoutesRegistersRetrieve(t *testing.T) {
	r := chi.NewRouter()
	adapter := rest.NewSwitchManagementAdapter(fakeSwitchUseCase{}, fakeRouterUseCase{})

	r.Route("/switch", func(cr chi.Router) {
		adapter.MountRoutes(cr)
	})

	req := httptest.NewRequest(http.MethodGet, "/switch/invalid", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code == http.StatusNotFound {
		t.Fatal("expected route to be registered")
	}
}

func TestSwitchManagementAdapterRetrieveRejectsInvalidID(t *testing.T) {
	r := chi.NewRouter()
	adapter := rest.NewSwitchManagementAdapter(fakeSwitchUseCase{}, fakeRouterUseCase{})

	r.Route("/switch", func(cr chi.Router) {
		adapter.MountRoutes(cr)
	})

	req := httptest.NewRequest(http.MethodGet, "/switch/not-a-uuid", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestSwitchManagementAdapterCreateAndAddSwitchToEdgeRouterSuccess(t *testing.T) {
	r := chi.NewRouter()

	edgeRouterID := mustID(t, "11111111-1111-1111-1111-111111111111")

	adapter := rest.NewSwitchManagementAdapter(
		fakeSwitchUseCase{
			createSwitchFunc: func(
				vendor valueobject.Vendor,
				model valueobject.Model,
				ip valueobject.IP,
				location valueobject.Location,
				switchType valueobject.SwitchType,
			) (entity.Switch, error) {
				return entity.NewSwitch(valueobject.ID{}, edgeRouterID, vendor, model, ip, location, switchType, nil), nil
			},
			addSwitchToEdgeRouterFunc: func(networkSwitch entity.Switch, edgeRouter entity.EdgeRouter) (entity.EdgeRouter, error) {
				edgeRouter.Switches[mustID(t, "22222222-2222-2222-2222-222222222222")] = networkSwitch
				return edgeRouter, nil
			},
		},
		fakeRouterUseCase{
			retrieveRouterFunc: func(id valueobject.ID) (entity.Router, error) {
				return entity.NewEdgeRouter(
					id,
					valueobject.VendorCisco,
					valueobject.ModelXYZ0001,
					mustIP(t, "10.0.0.1"),
					valueobject.NewLocation("main", "taipei", "taiwan", 100, "tw", 25.04, 121.56),
					nil,
				), nil
			},
			persistRouterFunc: func(router entity.Router) (entity.Router, error) {
				return router, nil
			},
		},
	)

	r.Route("/switch", func(cr chi.Router) {
		adapter.MountRoutes(cr)
	})

	body := bytes.NewBufferString(`{
		"vendor":"CISCO",
		"model":"XYZ0001",
		"ip":"10.0.0.2",
		"location":{"address":"main","city":"taipei","state":"taiwan","zipCode":100,"country":"tw","latitude":25.04,"longitude":121.56},
		"switchType":"LAYER 2"
	}`)
	req := httptest.NewRequest(http.MethodPost, "/switch/create/11111111-1111-1111-1111-111111111111", body)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var response map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if response["RouterType"] != "EDGE" {
		t.Fatalf("expected router type EDGE, got %v", response["RouterType"])
	}
}

func TestSwitchManagementAdapterCreateAndAddSwitchToEdgeRouterRejectsInvalidBody(t *testing.T) {
	r := chi.NewRouter()
	adapter := rest.NewSwitchManagementAdapter(fakeSwitchUseCase{}, fakeRouterUseCase{})

	r.Route("/switch", func(cr chi.Router) {
		adapter.MountRoutes(cr)
	})

	req := httptest.NewRequest(http.MethodPost, "/switch/create/11111111-1111-1111-1111-111111111111", bytes.NewBufferString(`{"vendor":`))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func mustIP(t *testing.T, raw string) valueobject.IP {
	t.Helper()

	ip, err := valueobject.NewIP(raw)
	if err != nil {
		t.Fatalf("NewIP() error = %v", err)
	}

	return ip
}
