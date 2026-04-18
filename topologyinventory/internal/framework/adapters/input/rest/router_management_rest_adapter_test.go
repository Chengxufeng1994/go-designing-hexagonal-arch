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

func TestRouterManagementAdapterAddRouterToCoreRouterSuccess(t *testing.T) {
	r := chi.NewRouter()
	routerID := mustID(t, "11111111-1111-1111-1111-111111111111")
	coreRouterID := mustID(t, "22222222-2222-2222-2222-222222222222")

	adapter := rest.NewRouterManagementAdapter(fakeRouterUseCase{
		retrieveRouterFunc: func(id valueobject.ID) (entity.Router, error) {
			switch id {
			case routerID:
				return entity.NewEdgeRouter(
					id,
					mustVendor(t, "CISCO"),
					mustModel(t, "XYZ0001"),
					mustRouterIP(t, "10.0.0.10"),
					valueobject.NewLocation("main", "Berlin", "BE", 10115, "Germany", 1, 1),
					nil,
				), nil
			case coreRouterID:
				return entity.NewCoreRouter(
					id,
					mustVendor(t, "CISCO"),
					mustModel(t, "XYZ0001"),
					mustRouterIP(t, "10.0.0.1"),
					valueobject.NewLocation("main", "Berlin", "BE", 10115, "Germany", 1, 1),
					nil,
				), nil
			default:
				return nil, nil
			}
		},
		addRouterToCoreRouterFunc: func(router entity.Router, coreRouter entity.CoreRouter) (entity.CoreRouter, error) {
			if err := coreRouter.AddRouter(router); err != nil {
				return entity.CoreRouter{}, err
			}
			return coreRouter, nil
		},
	})

	r.Route("/router", func(cr chi.Router) {
		adapter.MountRoutes(cr)
	})

	req := httptest.NewRequest(http.MethodPost, "/router/"+routerID.String()+"/to/"+coreRouterID.String(), nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var response map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	routers, ok := response["Routers"].(map[string]any)
	if !ok {
		t.Fatalf("expected Routers object in response, got %v", response["Routers"])
	}

	if _, ok := routers[routerID.String()]; !ok {
		t.Fatalf("expected router %s to be added", routerID)
	}
}

func TestRouterManagementAdapterChangeLocationSuccess(t *testing.T) {
	r := chi.NewRouter()
	routerID := mustID(t, "11111111-1111-1111-1111-111111111111")

	adapter := rest.NewRouterManagementAdapter(fakeRouterUseCase{
		retrieveRouterFunc: func(id valueobject.ID) (entity.Router, error) {
			return entity.NewCoreRouter(
				id,
				mustVendor(t, "CISCO"),
				mustModel(t, "XYZ0001"),
				mustRouterIP(t, "10.0.0.1"),
				valueobject.NewLocation("old", "Paris", "PA", 75000, "France", 1, 1),
				nil,
			), nil
		},
		changeLocationFunc: func(router entity.Router, location valueobject.Location) (entity.Router, error) {
			coreRouter := router.(entity.CoreRouter)
			return coreRouter.ChangeLocation(location)
		},
	})

	r.Route("/router", func(cr chi.Router) {
		adapter.MountRoutes(cr)
	})

	body := bytes.NewBufferString(`{"address":"main","city":"Berlin","state":"BE","zipCode":10115,"country":"Germany","latitude":52.52,"longitude":13.40}`)
	req := httptest.NewRequest(http.MethodPost, "/router/changeLocation/"+routerID.String(), body)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var response map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	location, ok := response["Location"].(map[string]any)
	if !ok {
		t.Fatalf("expected Location object in response, got %v", response["Location"])
	}

	if location["Country"] != "Germany" {
		t.Fatalf("expected changed country Germany, got %v", location["Country"])
	}
}

func TestRouterManagementAdapterChangeLocationRejectsInvalidBody(t *testing.T) {
	r := chi.NewRouter()
	adapter := rest.NewRouterManagementAdapter(fakeRouterUseCase{})

	r.Route("/router", func(cr chi.Router) {
		adapter.MountRoutes(cr)
	})

	req := httptest.NewRequest(http.MethodPost, "/router/changeLocation/11111111-1111-1111-1111-111111111111", bytes.NewBufferString(`{"address":`))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestRouterManagementAdapterGetRouterStatusSuccess(t *testing.T) {
	r := chi.NewRouter()
	expected := "Router with IP(ipAddress=55.0.0.1, protocol=IPV4) is alive!"

	adapter := rest.NewRouterManagementAdapter(fakeRouterUseCase{
		getRouterStatusFunc: func() string {
			return expected
		},
	})

	r.Route("/router", func(cr chi.Router) {
		adapter.MountRoutes(cr)
	})

	req := httptest.NewRequest(http.MethodGet, "/router/get-router-status", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var actual string
	if err := json.Unmarshal(rec.Body.Bytes(), &actual); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if actual != expected {
		t.Fatalf("expected %q, got %q", expected, actual)
	}
}

func mustVendor(t *testing.T, raw string) valueobject.Vendor {
	t.Helper()
	vendor, err := valueobject.NewVendor(raw)
	if err != nil {
		t.Fatalf("NewVendor() error = %v", err)
	}
	return vendor
}

func mustModel(t *testing.T, raw string) valueobject.Model {
	t.Helper()
	model, err := valueobject.NewModel(raw)
	if err != nil {
		t.Fatalf("NewModel() error = %v", err)
	}
	return model
}

func mustRouterIP(t *testing.T, raw string) valueobject.IP {
	t.Helper()
	ip, err := valueobject.NewIP(raw)
	if err != nil {
		t.Fatalf("NewIP() error = %v", err)
	}
	return ip
}

func mustID(t *testing.T, raw string) valueobject.ID {
	t.Helper()

	id, err := valueobject.NewID(raw)
	if err != nil {
		t.Fatalf("NewID() error = %v", err)
	}

	return id
}
