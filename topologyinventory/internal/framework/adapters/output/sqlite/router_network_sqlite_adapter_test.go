package sqlite

import (
	"testing"

	"topologyinventory/internal/domain/entity"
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

	routerID, _ := valueobject.NewID("ca23800e-9b5a-11eb-a8b3-0242ac130003")
	router, err := adapter.FetchRouterByID(routerID)
	if err != nil {
		t.Fatalf("FetchRouterByID() error = %v", err)
	}

	if router.ID.String() != "ca23800e-9b5a-11eb-a8b3-0242ac130003" {
		t.Fatalf("unexpected router id %q", router.ID.String())
	}

	networkSwitch := onlySQLiteSwitch(t, router)

	if len(networkSwitch.SwitchNetworks) != 3 {
		t.Fatalf("expected 3 networks, got %d", len(networkSwitch.SwitchNetworks))
	}

	if networkSwitch.SwitchNetworks[0].NetworkName != "HR" {
		t.Fatalf("unexpected network name %q", networkSwitch.SwitchNetworks[0].NetworkName)
	}
}

func TestRouterNetworkSQLiteAdapterPersistRouter(t *testing.T) {
	dbPath := t.TempDir() + "/sqlite.db"
	adapter, err := newRouterNetworkSQLiteAdapter(dbPath)
	if err != nil {
		t.Fatalf("newRouterNetworkSQLiteAdapter() error = %v", err)
	}

	routerID, _ := valueobject.NewID("ca23800e-9b5a-11eb-a8b3-0242ac130003")
	router, err := adapter.FetchRouterByID(routerID)
	if err != nil {
		t.Fatalf("FetchRouterByID() error = %v", err)
	}

	newAddress, _ := valueobject.NewIP("40.0.0.0")
	newNetwork, _ := valueobject.NewNetwork(newAddress, "Finance", 8)
	switchID, networkSwitch := onlySQLiteSwitchWithID(t, router)
	networkSwitch.AddNetworkToSwitch(newNetwork)
	router.Switches[switchID] = networkSwitch

	if err := adapter.PersistRouter(router); err != nil {
		t.Fatalf("PersistRouter() error = %v", err)
	}

	updatedRouter, err := adapter.FetchRouterByID(routerID)
	if err != nil {
		t.Fatalf("FetchRouterByID() after persist error = %v", err)
	}

	updatedSwitch := onlySQLiteSwitch(t, updatedRouter)
	if len(updatedSwitch.SwitchNetworks) != 4 {
		t.Fatalf("expected 4 networks, got %d", len(updatedSwitch.SwitchNetworks))
	}

	if updatedSwitch.SwitchNetworks[3].NetworkName != "Finance" {
		t.Fatalf("unexpected fourth network name %q", updatedSwitch.SwitchNetworks[3].NetworkName)
	}
}

func onlySQLiteSwitch(t *testing.T, router entity.EdgeRouter) entity.Switch {
	t.Helper()
	for _, networkSwitch := range router.Switches {
		return networkSwitch
	}

	t.Fatalf("expected one switch")
	return entity.Switch{}
}

func onlySQLiteSwitchWithID(t *testing.T, router entity.EdgeRouter) (valueobject.ID, entity.Switch) {
	t.Helper()
	for id, networkSwitch := range router.Switches {
		return id, networkSwitch
	}

	t.Fatalf("expected one switch")
	return valueobject.ID{}, entity.Switch{}
}
