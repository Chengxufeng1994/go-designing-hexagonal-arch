package sqlite

import (
	"testing"

	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
)

func TestSwitchManagementSQLiteAdapterRetrieveSwitch(t *testing.T) {
	dbPath := t.TempDir() + "/sqlite.db"
	store, err := NewSQLiteStoreForPath(dbPath)
	if err != nil {
		t.Fatalf("NewSQLiteStoreForPath() error = %v", err)
	}
	routerAdapter := NewRouterManagementSQLiteAdapter(store)
	switchAdapter := NewSwitchManagementSQLiteAdapter(store)

	switchID := mustSQLiteID(t, "22222222-2222-2222-2222-222222222222")
	networkSwitch := entity.NewSwitch(
		switchID,
		valueobject.ID{},
		sqliteTestVendor(t),
		sqliteTestModel(t),
		sqliteTestIP(t, "10.0.0.2"),
		sqliteTestLocation(),
		sqliteTestSwitchType(t, "layer 2"),
		nil,
	)
	edgeRouter := entity.NewEdgeRouter(
		valueobject.ID{},
		sqliteTestVendor(t),
		sqliteTestModel(t),
		sqliteTestIP(t, "192.168.0.50"),
		sqliteTestLocation(),
		map[valueobject.ID]entity.Switch{switchID: networkSwitch},
	)

	if _, err := routerAdapter.PersistRouter(edgeRouter); err != nil {
		t.Fatalf("PersistRouter() error = %v", err)
	}

	retrieved, err := switchAdapter.RetrieveSwitch(switchID)
	if err != nil {
		t.Fatalf("RetrieveSwitch() error = %v", err)
	}

	if retrieved.Vendor != sqliteTestVendor(t) {
		t.Fatalf("unexpected vendor %q", retrieved.Vendor.Value())
	}
	if retrieved.IP.Value() != "10.0.0.2" {
		t.Fatalf("unexpected ip %q", retrieved.IP.Value())
	}
}
