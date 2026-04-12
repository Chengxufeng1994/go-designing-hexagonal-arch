package bootstrap_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"topologyinventory/internal/bootstrap"
)

func TestNewAppBuildsHTTPHandler(t *testing.T) {
	cfg := bootstrap.Config{
		SQLitePath: t.TempDir() + "/sqlite.db",
	}

	app, err := bootstrap.NewApp(cfg)
	if err != nil {
		t.Fatalf("NewApp() error = %v", err)
	}

	if app.Handler == nil {
		t.Fatal("expected Handler to be initialized")
	}
}

func TestNewAppRegistersManagementRoutes(t *testing.T) {
	cfg := bootstrap.Config{
		SQLitePath: t.TempDir() + "/sqlite.db",
	}

	app, err := bootstrap.NewApp(cfg)
	if err != nil {
		t.Fatalf("NewApp() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/router/retrieve/11111111-1111-1111-1111-111111111111", nil)
	rec := httptest.NewRecorder()

	app.Handler.ServeHTTP(rec, req)

	if rec.Code == http.StatusNotFound {
		t.Fatal("expected route to be registered")
	}
}

func TestNewAppNetworkRouteUsesBootstrapWiring(t *testing.T) {
	cfg := bootstrap.Config{
		SQLitePath: t.TempDir() + "/sqlite.db",
	}

	app, err := bootstrap.NewApp(cfg)
	if err != nil {
		t.Fatalf("NewApp() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/network/remove?switchId=11111111-1111-1111-1111-111111111111&name=test", nil)
	rec := httptest.NewRecorder()

	app.Handler.ServeHTTP(rec, req)

	if rec.Code == http.StatusNotFound {
		t.Fatal("expected network route to be wired")
	}
}
