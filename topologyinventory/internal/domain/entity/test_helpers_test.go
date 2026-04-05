package entity_test

import "topologyinventory/internal/domain/valueobject"

func entityTestID(value string) valueobject.ID {
	id, _ := valueobject.NewID(value)
	return id
}

func entityTestVendor() valueobject.Vendor {
	vendor, _ := valueobject.NewVendor("cisco")
	return vendor
}

func entityTestModel() valueobject.Model {
	model, _ := valueobject.NewModel("xyz0001")
	return model
}

func entityTestIP() valueobject.IP {
	ip, _ := valueobject.NewIP("192.168.0.10")
	return ip
}

func entityTestOtherIP() valueobject.IP {
	ip, _ := valueobject.NewIP("192.168.0.11")
	return ip
}

func entityTestLocation() valueobject.Location {
	return valueobject.NewLocation("1 Main St", "Taipei", "Taipei", 100, "Taiwan", 25.0330, 121.5654)
}

func entityTestOtherLocation() valueobject.Location {
	return valueobject.NewLocation("2 Main St", "Tokyo", "Tokyo", 100, "Japan", 35.6764, 139.6500)
}

func entityTestSwitchType() valueobject.SwitchType {
	switchType, _ := valueobject.NewSwitchType("layer 2")
	return switchType
}

func mustEntityNetwork(t interface {
	Helper()
	Fatalf(string, ...any)
}, address, name string, cidr int) valueobject.Network {
	t.Helper()
	ip, err := valueobject.NewIP(address)
	if err != nil {
		t.Fatalf("NewIP() error = %v", err)
	}

	network, err := valueobject.NewNetwork(ip, name, cidr)
	if err != nil {
		t.Fatalf("NewNetwork() error = %v", err)
	}

	return network
}
