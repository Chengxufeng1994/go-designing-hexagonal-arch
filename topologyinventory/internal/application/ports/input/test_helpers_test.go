package input_test

import "topologyinventory/internal/domain/valueobject"

func inputTestVendor() valueobject.Vendor {
	vendor, _ := valueobject.NewVendor("cisco")
	return vendor
}

func inputTestModel() valueobject.Model {
	model, _ := valueobject.NewModel("xyz0001")
	return model
}

func inputTestIP() valueobject.IP {
	ip, _ := valueobject.NewIP("192.168.0.10")
	return ip
}

func inputTestLocation() valueobject.Location {
	return valueobject.NewLocation("1 Main St", "Taipei", "Taipei", 100, "Taiwan", 25.0330, 121.5654)
}

func mustInputID(t interface{ Fatal(...any) }, s string) valueobject.ID {
	id, err := valueobject.NewID(s)
	if err != nil {
		t.Fatal(err)
	}
	return id
}
