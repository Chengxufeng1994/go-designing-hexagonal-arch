package sqlite

import (
	"testing"

	"topologyinventory/internal/domain/valueobject"
)

func TestNewRouterNetworkSQLiteAdapter(t *testing.T) {
	dbPath := t.TempDir() + "/sqlite.db"
	adapter, err := newRouterNetworkSQLiteAdapter(dbPath)
	if err != nil {
		t.Fatalf("newRouterNetworkSQLiteAdapter() error = %v", err)
	}

	if adapter.db == nil {
		t.Fatalf("expected sqlite database to be initialized")
	}
}

func TestRouterNetworkSQLiteAdapterFetchRouterByID(t *testing.T) {
	dbPath := t.TempDir() + "/sqlite.db"
	adapter, err := newRouterNetworkSQLiteAdapter(dbPath)
	if err != nil {
		t.Fatalf("newRouterNetworkSQLiteAdapter() error = %v", err)
	}

	routerID, _ := valueobject.NewRouterID("ca23800e-9b5a-11eb-a8b3-0242ac130003")
	router, err := adapter.FetchRouterByID(routerID)
	if err != nil {
		t.Fatalf("FetchRouterByID() error = %v", err)
	}

	if router.RouterID.String() != "ca23800e-9b5a-11eb-a8b3-0242ac130003" {
		t.Fatalf("unexpected router id %q", router.RouterID.String())
	}

	networks := router.NetworkSwitch.GetNetworks()
	if len(networks) != 3 {
		t.Fatalf("expected 3 networks, got %d", len(networks))
	}

	if networks[0].Name != "HR" {
		t.Fatalf("unexpected network name %q", networks[0].Name)
	}

	if networks[1].Name != "Marketing" {
		t.Fatalf("unexpected second network name %q", networks[1].Name)
	}

	if networks[2].Name != "Engineering" {
		t.Fatalf("unexpected third network name %q", networks[2].Name)
	}
}

func TestRouterNetworkSQLiteAdapterPersistRouter(t *testing.T) {
	dbPath := t.TempDir() + "/sqlite.db"
	adapter, err := newRouterNetworkSQLiteAdapter(dbPath)
	if err != nil {
		t.Fatalf("newRouterNetworkSQLiteAdapter() error = %v", err)
	}

	routerID, _ := valueobject.NewRouterID("ca23800e-9b5a-11eb-a8b3-0242ac130003")
	router, err := adapter.FetchRouterByID(routerID)
	if err != nil {
		t.Fatalf("FetchRouterByID() error = %v", err)
	}

	newAddress, _ := valueobject.NewIP("20.0.0.0")
	newNetwork, _ := valueobject.NewNetwork(newAddress, "Marketing", 8)
	router.AddNetworkToSwitch(newNetwork)

	if err := adapter.PersistRouter(router); err != nil {
		t.Fatalf("PersistRouter() error = %v", err)
	}

	updatedRouter, err := adapter.FetchRouterByID(routerID)
	if err != nil {
		t.Fatalf("FetchRouterByID() after persist error = %v", err)
	}

	networks := updatedRouter.NetworkSwitch.GetNetworks()
	if len(networks) != 4 {
		t.Fatalf("expected 4 networks, got %d", len(networks))
	}

	if networks[3].Name != "Marketing" {
		t.Fatalf("unexpected fourth network name %q", networks[3].Name)
	}
}
