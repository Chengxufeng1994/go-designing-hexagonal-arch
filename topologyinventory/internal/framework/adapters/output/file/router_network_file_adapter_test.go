package file

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

func TestRouterNetworkFileAdapterFetchRouterByID(t *testing.T) {
	routerNetworkFileAdapterInstance = nil
	routerNetworkFileAdapterOnce = sync.Once{}
	t.Cleanup(func() {
		routerNetworkFileAdapterInstance = nil
		routerNetworkFileAdapterOnce = sync.Once{}
	})

	adapter := NewRouterNetworkFileAdapter()
	routerID, _ := valueobject.NewID("ca23800e-9b5a-11eb-a8b3-0242ac130003")

	router, err := adapter.FetchRouterByID(routerID)
	if err != nil {
		t.Fatalf("FetchRouterByID() error = %v", err)
	}

	if router.ID.String() != "ca23800e-9b5a-11eb-a8b3-0242ac130003" {
		t.Fatalf("unexpected router id %q", router.ID.String())
	}

	networkSwitch := onlySwitch(t, router)

	if len(networkSwitch.SwitchNetworks) != 1 {
		t.Fatalf("expected 1 network, got %d", len(networkSwitch.SwitchNetworks))
	}

	if networkSwitch.SwitchNetworks[0].NetworkName != "HR" {
		t.Fatalf("unexpected network name %q", networkSwitch.SwitchNetworks[0].NetworkName)
	}
}

func TestRouterNetworkFileAdapterPersistRouter(t *testing.T) {
	sourcePath := filepath.Join("..", "..", "..", "..", "..", "data", "inventory.example.json")
	sourceContent, err := os.ReadFile(sourcePath)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	tempDir := t.TempDir()
	tempPath := filepath.Join(tempDir, "inventory.json")
	if err := os.WriteFile(tempPath, sourceContent, 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	adapter := newRouterNetworkFileAdapter(tempPath)
	routerID, _ := valueobject.NewID("ca23800e-9b5a-11eb-a8b3-0242ac130003")
	router, err := adapter.FetchRouterByID(routerID)
	if err != nil {
		t.Fatalf("FetchRouterByID() error = %v", err)
	}

	newAddress, _ := valueobject.NewIP("20.0.0.0")
	newNetwork, _ := valueobject.NewNetwork(newAddress, "Marketing", 8)
	switchID, networkSwitch := onlySwitchWithID(t, router)
	networkSwitch.AddNetworkToSwitch(newNetwork)
	router.Switches[switchID] = networkSwitch

	if err := adapter.PersistRouter(router); err != nil {
		t.Fatalf("PersistRouter() error = %v", err)
	}

	reloaded := newRouterNetworkFileAdapter(tempPath)
	updatedRouter, err := reloaded.FetchRouterByID(routerID)
	if err != nil {
		t.Fatalf("FetchRouterByID() after persist error = %v", err)
	}

	updatedSwitch := onlySwitch(t, updatedRouter)
	if len(updatedSwitch.SwitchNetworks) != 2 {
		t.Fatalf("expected 2 networks, got %d", len(updatedSwitch.SwitchNetworks))
	}

	if updatedSwitch.SwitchNetworks[1].NetworkName != "Marketing" {
		t.Fatalf("unexpected second network name %q", updatedSwitch.SwitchNetworks[1].NetworkName)
	}
}

func onlySwitch(t *testing.T, router entity.EdgeRouter) entity.Switch {
	t.Helper()
	for _, networkSwitch := range router.Switches {
		return networkSwitch
	}

	t.Fatalf("expected one switch")
	return entity.Switch{}
}

func onlySwitchWithID(t *testing.T, router entity.EdgeRouter) (valueobject.ID, entity.Switch) {
	t.Helper()
	for id, networkSwitch := range router.Switches {
		return id, networkSwitch
	}

	t.Fatalf("expected one switch")
	return valueobject.ID{}, entity.Switch{}
}

func TestNewRouterNetworkFileAdapterSingleton(t *testing.T) {
	routerNetworkFileAdapterInstance = nil
	routerNetworkFileAdapterOnce = sync.Once{}
	t.Cleanup(func() {
		routerNetworkFileAdapterInstance = nil
		routerNetworkFileAdapterOnce = sync.Once{}
	})

	first := NewRouterNetworkFileAdapter()
	second := NewRouterNetworkFileAdapter()

	if first != second {
		t.Fatalf("expected singleton instance")
	}
}

func TestRouterNetworkFileAdapterCreatesRuntimeInventoryFromExample(t *testing.T) {
	sourcePath := filepath.Join("..", "..", "..", "..", "..", "data", "inventory.example.json")
	sourceContent, err := os.ReadFile(sourcePath)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	tempDir := t.TempDir()
	tempPath := filepath.Join(tempDir, "inventory.json")

	if err := ensureRuntimeInventoryFile(tempPath); err != nil {
		t.Fatalf("ensureRuntimeInventoryFile() error = %v", err)
	}

	gotContent, err := os.ReadFile(tempPath)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	if string(gotContent) != string(sourceContent) {
		t.Fatalf("expected runtime inventory to match inventory.example.json")
	}
}
