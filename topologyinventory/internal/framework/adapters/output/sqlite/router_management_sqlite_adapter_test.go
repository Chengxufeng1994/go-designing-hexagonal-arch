package sqlite

import (
	"testing"

	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
)

func TestRouterManagementSQLiteAdapterPersistAndRetrieveRouter(t *testing.T) {
	dbPath := t.TempDir() + "/sqlite.db"
	store, err := NewSQLiteStoreForPath(dbPath)
	if err != nil {
		t.Fatalf("NewSQLiteStoreForPath() error = %v", err)
	}
	adapter := NewRouterManagementSQLiteAdapter(store)

	router := entity.NewRouter(
		valueobject.ID{},
		sqliteTestVendor(t),
		sqliteTestModel(t),
		sqliteTestIP(t, "192.168.0.20"),
		sqliteTestLocation(),
		sqliteTestRouterType(t, "edge"),
	)

	persisted, err := adapter.PersistRouter(router)
	if err != nil {
		t.Fatalf("PersistRouter() error = %v", err)
	}
	persistedRouter, ok := persisted.(entity.RouterBase)
	if !ok {
		t.Fatalf("expected entity.RouterBase from PersistRouter, got %T", persisted)
	}

	raw, err := adapter.RetrieveRouter(persistedRouter.ID)
	if err != nil {
		t.Fatalf("RetrieveRouter() error = %v", err)
	}
	retrieved, ok := raw.(entity.EdgeRouter)
	if !ok {
		t.Fatalf("expected entity.EdgeRouter, got %T", raw)
	}

	if retrieved.Vendor != sqliteTestVendor(t) {
		t.Fatalf("unexpected vendor %q", retrieved.Vendor.Value())
	}
	if retrieved.IP.Value() != "192.168.0.20" {
		t.Fatalf("unexpected ip %q", retrieved.IP.Value())
	}
}

func TestRouterManagementSQLiteAdapterPersistAndRetrieveCoreRouter(t *testing.T) {
	dbPath := t.TempDir() + "/sqlite.db"
	store, err := NewSQLiteStoreForPath(dbPath)
	if err != nil {
		t.Fatalf("NewSQLiteStoreForPath() error = %v", err)
	}
	adapter := NewRouterManagementSQLiteAdapter(store)

	childRouter := entity.NewRouter(
		mustSQLiteID(t, "11111111-1111-1111-1111-111111111111"),
		sqliteTestVendor(t),
		sqliteTestOtherModel(t),
		sqliteTestIP(t, "192.168.0.21"),
		sqliteTestLocation(),
		sqliteTestRouterType(t, "edge"),
	)
	coreRouter := entity.NewCoreRouter(
		valueobject.ID{},
		sqliteTestVendor(t),
		sqliteTestModel(t),
		sqliteTestIP(t, "192.168.0.22"),
		sqliteTestLocation(),
		map[valueobject.ID]entity.Router{childRouter.ID: childRouter},
	)

	persisted, err := adapter.PersistRouter(coreRouter)
	if err != nil {
		t.Fatalf("PersistRouter(CoreRouter) error = %v", err)
	}
	persistedCore, ok := persisted.(entity.CoreRouter)
	if !ok {
		t.Fatalf("expected entity.CoreRouter from PersistRouter, got %T", persisted)
	}

	raw, err := adapter.RetrieveRouter(persistedCore.ID)
	if err != nil {
		t.Fatalf("RetrieveRouter() error = %v", err)
	}
	retrieved, ok := raw.(entity.CoreRouter)
	if !ok {
		t.Fatalf("expected entity.CoreRouter, got %T", raw)
	}

	if len(retrieved.Routers) != 1 {
		t.Fatalf("expected 1 child router, got %d", len(retrieved.Routers))
	}
}

func TestRouterManagementSQLiteAdapterRemoveRouter(t *testing.T) {
	dbPath := t.TempDir() + "/sqlite.db"
	store, err := NewSQLiteStoreForPath(dbPath)
	if err != nil {
		t.Fatalf("NewSQLiteStoreForPath() error = %v", err)
	}
	adapter := NewRouterManagementSQLiteAdapter(store)

	router := entity.NewRouter(
		valueobject.ID{},
		sqliteTestVendor(t),
		sqliteTestModel(t),
		sqliteTestIP(t, "192.168.0.30"),
		sqliteTestLocation(),
		sqliteTestRouterType(t, "edge"),
	)

	persisted, err := adapter.PersistRouter(router)
	if err != nil {
		t.Fatalf("PersistRouter() error = %v", err)
	}
	persistedRouter, ok := persisted.(entity.RouterBase)
	if !ok {
		t.Fatalf("expected entity.RouterBase from PersistRouter, got %T", persisted)
	}

	removed, err := adapter.RemoveRouter(persistedRouter.ID)
	if err != nil {
		t.Fatalf("RemoveRouter() error = %v", err)
	}
	if removed == nil {
		t.Fatal("expected removed router to be returned")
	}

	if _, err := adapter.RetrieveRouter(persistedRouter.ID); err == nil {
		t.Fatal("expected RetrieveRouter() to fail after removal")
	}
}

func mustSQLiteID(t *testing.T, value string) valueobject.ID {
	t.Helper()
	id, err := valueobject.NewID(value)
	if err != nil {
		t.Fatalf("NewID() error = %v", err)
	}
	return id
}
