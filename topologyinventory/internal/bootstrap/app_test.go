package bootstrap_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"topologyinventory/internal/bootstrap"
)

func TestLoadConfigReadsYAMLAndAppliesEnvOverrides(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(configPath, []byte("sqlitePath: /yaml/sqlite.db\nhttpAddr: \":18080\"\nappSecret: yaml-secret\n"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	t.Setenv("TOPOLOGYINVENTORY_CONFIG_PATH", configPath)
	t.Setenv("TOPOLOGYINVENTORY_SQLITE_PATH", "/env/sqlite.db")
	t.Setenv("TOPOLOGYINVENTORY_APP_SECRET", "env-secret")

	cfg, err := bootstrap.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.SQLitePath != "/env/sqlite.db" {
		t.Fatalf("expected SQLitePath from env override, got %q", cfg.SQLitePath)
	}
	if cfg.HTTPAddr != ":18080" {
		t.Fatalf("expected HTTPAddr from yaml, got %q", cfg.HTTPAddr)
	}
	if cfg.AppSecret != "env-secret" {
		t.Fatalf("expected AppSecret from env override, got %q", cfg.AppSecret)
	}
}

func TestLoadConfigAllowsMissingYAMLWhenEnvProvidesValues(t *testing.T) {
	for _, key := range []string{
		"TOPOLOGYINVENTORY_CONFIG_PATH",
		"TOPOLOGYINVENTORY_SQLITE_PATH",
		"TOPOLOGYINVENTORY_HTTP_ADDR",
		"TOPOLOGYINVENTORY_APP_SECRET",
	} {
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("Unsetenv(%s) error = %v", key, err)
		}
	}

	t.Setenv("TOPOLOGYINVENTORY_CONFIG_PATH", filepath.Join(t.TempDir(), "missing.yaml"))
	t.Setenv("TOPOLOGYINVENTORY_HTTP_ADDR", ":19090")

	cfg, err := bootstrap.LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.HTTPAddr != ":19090" {
		t.Fatalf("expected HTTPAddr from env, got %q", cfg.HTTPAddr)
	}
}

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

	req := httptest.NewRequest(http.MethodGet, "/router/11111111-1111-1111-1111-111111111111", nil)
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

	req := httptest.NewRequest(
		http.MethodDelete,
		"/network/test/from/11111111-1111-1111-1111-111111111111",
		nil,
	)
	rec := httptest.NewRecorder()

	app.Handler.ServeHTTP(rec, req)

	if rec.Code == http.StatusNotFound {
		t.Fatal("expected network route to be wired")
	}
}

func TestNewAppRegistersSwaggerRoute(t *testing.T) {
	cfg := bootstrap.Config{
		SQLitePath: t.TempDir() + "/sqlite.db",
	}

	app, err := bootstrap.NewApp(cfg)
	if err != nil {
		t.Fatalf("NewApp() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil)
	rec := httptest.NewRecorder()

	app.Handler.ServeHTTP(rec, req)

	if rec.Code == http.StatusNotFound {
		t.Fatal("expected swagger route to be registered")
	}
}
