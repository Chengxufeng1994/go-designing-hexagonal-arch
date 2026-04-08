package sqlite

import (
	"testing"

	"topologyinventory/internal/domain/valueobject"
)

func sqliteTestVendor(t *testing.T) valueobject.Vendor {
	t.Helper()
	vendor, err := valueobject.NewVendor("cisco")
	if err != nil {
		t.Fatalf("NewVendor() error = %v", err)
	}
	return vendor
}

func sqliteTestModel(t *testing.T) valueobject.Model {
	t.Helper()
	model, err := valueobject.NewModel("xyz0001")
	if err != nil {
		t.Fatalf("NewModel() error = %v", err)
	}
	return model
}

func sqliteTestOtherModel(t *testing.T) valueobject.Model {
	t.Helper()
	model, err := valueobject.NewModel("xyz0002")
	if err != nil {
		t.Fatalf("NewModel() error = %v", err)
	}
	return model
}

func sqliteTestIP(t *testing.T, address string) valueobject.IP {
	t.Helper()
	ip, err := valueobject.NewIP(address)
	if err != nil {
		t.Fatalf("NewIP() error = %v", err)
	}
	return ip
}

func sqliteTestLocation() valueobject.Location {
	return valueobject.NewLocation("1 Main St", "Taipei", "Taipei", 100, "Taiwan", 25.0330, 121.5654)
}

func sqliteTestRouterType(t *testing.T, raw string) valueobject.RouterType {
	t.Helper()
	routerType, err := valueobject.NewRouterType(raw)
	if err != nil {
		t.Fatalf("NewRouterType() error = %v", err)
	}
	return routerType
}

func sqliteTestSwitchType(t *testing.T, raw string) valueobject.SwitchType {
	t.Helper()
	switchType, err := valueobject.NewSwitchType(raw)
	if err != nil {
		t.Fatalf("NewSwitchType() error = %v", err)
	}
	return switchType
}
