package rest_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
	rest "topologyinventory/internal/framework/adapters/input/rest"
)

func TestRouterManagementAdapterMountRoutesRegistersRetrieve(t *testing.T) {
	r := chi.NewRouter()
	adapter := rest.NewRouterManagementAdapter(fakeRouterUseCase{})

	r.Route("/router", func(cr chi.Router) {
		adapter.MountRoutes(cr)
	})

	req := httptest.NewRequest(http.MethodGet, "/router/invalid", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code == http.StatusNotFound {
		t.Fatal("expected route to be registered")
	}
}

func TestRouterManagementAdapterRetrieveRejectsInvalidID(t *testing.T) {
	r := chi.NewRouter()
	adapter := rest.NewRouterManagementAdapter(fakeRouterUseCase{})

	r.Route("/router", func(cr chi.Router) {
		adapter.MountRoutes(cr)
	})

	req := httptest.NewRequest(http.MethodGet, "/router/not-a-uuid", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestRouterManagementAdapterCreateRouterSuccess(t *testing.T) {
	r := chi.NewRouter()

	adapter := rest.NewRouterManagementAdapter(fakeRouterUseCase{
		createRouterFunc: func(
			id valueobject.ID,
			vendor valueobject.Vendor,
			model valueobject.Model,
			ip valueobject.IP,
			location valueobject.Location,
			routerType valueobject.RouterType,
		) (entity.Router, error) {
			return entity.NewEdgeRouter(id, vendor, model, ip, location, nil), nil
		},
		persistRouterFunc: func(router entity.Router) (entity.Router, error) {
			return entity.NewEdgeRouter(
				mustID(t, "11111111-1111-1111-1111-111111111111"),
				router.GetVendor(),
				router.GetModel(),
				router.GetIP(),
				router.GetLocation(),
				nil,
			), nil
		},
	})

	r.Route("/router", func(cr chi.Router) {
		adapter.MountRoutes(cr)
	})

	body := bytes.NewBufferString(`{
		"vendor":"CISCO",
		"model":"XYZ0001",
		"ip":"10.0.0.1",
		"location":{"address":"main","city":"taipei","state":"taiwan","zipCode":100,"country":"tw","latitude":25.04,"longitude":121.56},
		"routerType":"EDGE"
	}`)
	req := httptest.NewRequest(http.MethodPost, "/router/", body)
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

func TestRouterManagementAdapterCreateRouterRejectsInvalidBody(t *testing.T) {
	r := chi.NewRouter()
	adapter := rest.NewRouterManagementAdapter(fakeRouterUseCase{})

	r.Route("/router", func(cr chi.Router) {
		adapter.MountRoutes(cr)
	})

	req := httptest.NewRequest(http.MethodPost, "/router/", bytes.NewBufferString(`{"vendor":`))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func mustID(t *testing.T, raw string) valueobject.ID {
	t.Helper()

	id, err := valueobject.NewID(raw)
	if err != nil {
		t.Fatalf("NewID() error = %v", err)
	}

	return id
}
