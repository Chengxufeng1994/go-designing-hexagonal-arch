package mappers_test

import "topologyinventory/internal/domain/valueobject"

func mapperTestVendor() valueobject.Vendor {
	vendor, _ := valueobject.NewVendor("cisco")
	return vendor
}

func mapperTestModel() valueobject.Model {
	model, _ := valueobject.NewModel("xyz0001")
	return model
}

func mapperTestIP() valueobject.IP {
	ip, _ := valueobject.NewIP("192.168.0.10")
	return ip
}

func mapperTestLocation() valueobject.Location {
	return valueobject.NewLocation("1 Main St", "Taipei", "Taipei", 100, "Taiwan", 25.0330, 121.5654)
}
