package entity_test

import (
	"testing"

	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
)

func TestCoreRouterChangeLocation(t *testing.T) {
	router := entity.NewCoreRouter(
		mustEntityID(t, "11111111-1111-1111-1111-111111111111"),
		mustEntityVendor(t),
		mustEntityModel(t),
		mustEntityIP(t, "10.0.0.1"),
		valueobject.NewLocation("street", "Taipei", "TW", 100, "Taiwan", 1, 1),
		nil,
	)

	updatedRouter, err := router.ChangeLocation(
		valueobject.NewLocation("street", "Berlin", "BE", 10115, "Germany", 1, 1),
	)
	if err != nil {
		t.Fatalf("ChangeLocation() error = %v", err)
	}

	coreRouter, ok := updatedRouter.(entity.CoreRouter)
	if !ok {
		t.Fatalf("expected CoreRouter, got %T", updatedRouter)
	}

	if coreRouter.Location.Country != "Germany" {
		t.Fatalf("expected country Germany, got %q", coreRouter.Location.Country)
	}
}

func TestEdgeRouterChangeLocationRequiresAllowedCountryAndCity(t *testing.T) {
	router := entity.NewEdgeRouter(
		mustEntityID(t, "22222222-2222-2222-2222-222222222222"),
		mustEntityVendor(t),
		mustEntityModel(t),
		mustEntityIP(t, "10.0.0.2"),
		valueobject.NewLocation("street", "Taipei", "TW", 100, "Taiwan", 1, 1),
		nil,
	)

	if _, err := router.ChangeLocation(
		valueobject.NewLocation("street", "Berlin", "BE", 10115, "Germany", 1, 1),
	); err != nil {
		t.Fatalf("expected allowed edge router location, got %v", err)
	}

	if _, err := router.ChangeLocation(
		valueobject.NewLocation("street", "Munich", "BY", 80331, "Germany", 1, 1),
	); err == nil {
		t.Fatal("expected disallowed city error")
	}
}

func mustEntityID(t *testing.T, raw string) valueobject.ID {
	t.Helper()
	id, err := valueobject.NewID(raw)
	if err != nil {
		t.Fatalf("NewID() error = %v", err)
	}
	return id
}

func mustEntityVendor(t *testing.T) valueobject.Vendor {
	t.Helper()
	vendor, err := valueobject.NewVendor("CISCO")
	if err != nil {
		t.Fatalf("NewVendor() error = %v", err)
	}
	return vendor
}

func mustEntityModel(t *testing.T) valueobject.Model {
	t.Helper()
	model, err := valueobject.NewModel("XYZ0001")
	if err != nil {
		t.Fatalf("NewModel() error = %v", err)
	}
	return model
}

func mustEntityIP(t *testing.T, raw string) valueobject.IP {
	t.Helper()
	ip, err := valueobject.NewIP(raw)
	if err != nil {
		t.Fatalf("NewIP() error = %v", err)
	}
	return ip
}
