package entity_test

import (
	"testing"

	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

func TestConcreteRoutersUseConsistentTypeAndSharedID(t *testing.T) {
	id, _ := valueobject.NewID("11111111-1111-1111-1111-111111111111")

	coreRouter := entity.NewCoreRouter(
		id,
		entityTestVendor(),
		entityTestModel(),
		entityTestIP(),
		entityTestLocation(),
		map[valueobject.ID]entity.Router{},
	)
	if coreRouter.ID.String() != id.String() {
		t.Fatalf("expected core router id %q, got %q", id.String(), coreRouter.ID.String())
	}

	if !coreRouter.RouterType.Equal(valueobject.RouterTypeCore) {
		t.Fatalf("expected core router type CORE, got %q", coreRouter.RouterType.Value())
	}

	edgeRouter := entity.NewEdgeRouter(
		id,
		entityTestVendor(),
		entityTestModel(),
		entityTestIP(),
		entityTestLocation(),
		map[valueobject.ID]entity.Switch{},
	)
	if edgeRouter.ID.String() != id.String() {
		t.Fatalf("expected edge router id %q, got %q", id.String(), edgeRouter.ID.String())
	}

	if !edgeRouter.RouterType.Equal(valueobject.RouterTypeEdge) {
		t.Fatalf("expected edge router type EDGE, got %q", edgeRouter.RouterType.Value())
	}
}

func TestSwitchBelongsToEquipmentFamily(t *testing.T) {
	id, _ := valueobject.NewID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	switchType, _ := valueobject.NewSwitchType("layer 3")
	address, _ := valueobject.NewIP("192.168.0.10")

	networkSwitch := entity.NewSwitch(
		id,
		entityTestVendor(),
		entityTestModel(),
		address,
		entityTestLocation(),
		switchType,
		nil,
	)

	if networkSwitch.ID.String() != id.String() {
		t.Fatalf("expected switch id %q, got %q", id.String(), networkSwitch.ID.String())
	}
}

func TestConcreteEquipmentEmbedsSharedEquipmentState(t *testing.T) {
	routerID, _ := valueobject.NewID("11111111-1111-1111-1111-111111111111")
	switchID, _ := valueobject.NewID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	switchType, _ := valueobject.NewSwitchType("layer 3")
	address, _ := valueobject.NewIP("192.168.0.10")

	router := entity.NewCoreRouter(
		routerID,
		entityTestVendor(),
		entityTestModel(),
		entityTestIP(),
		entityTestLocation(),
		map[valueobject.ID]entity.Router{},
	)
	networkSwitch := entity.NewSwitch(switchID, valueobject.Vendor(""), valueobject.Model(""), address, valueobject.Location{}, switchType, nil)

	if router.Equipment.ID.String() != routerID.String() {
		t.Fatalf("expected router embedded equipment id %q, got %q", routerID.String(), router.Equipment.ID.String())
	}

	if networkSwitch.Equipment.ID.String() != switchID.String() {
		t.Fatalf("expected switch embedded equipment id %q, got %q", switchID.String(), networkSwitch.Equipment.ID.String())
	}
}

func TestDetailedEquipmentCarriesSharedChapter06Fields(t *testing.T) {
	id, _ := valueobject.NewID("11111111-1111-1111-1111-111111111111")
	vendor, _ := valueobject.NewVendor("cisco")
	model, _ := valueobject.NewModel("xyz0001")
	ip, _ := valueobject.NewIP("192.168.0.10")
	location := valueobject.NewLocation(
		"1 Main St",
		"Taipei",
		"Taipei",
		100,
		"Taiwan",
		25.0330,
		121.5654,
	)

	equipment := entity.NewEquipment(id, vendor, model, ip, location)

	if equipment.ID.String() != id.String() {
		t.Fatalf("expected id %q, got %q", id.String(), equipment.ID.String())
	}

	if !equipment.Vendor.Equal(vendor) {
		t.Fatalf("expected vendor %q, got %q", vendor.Value(), equipment.Vendor.Value())
	}

	if !equipment.Model.Equal(model) {
		t.Fatalf("expected model %q, got %q", model.Value(), equipment.Model.Value())
	}

	if equipment.IP.Value() != ip.Value() {
		t.Fatalf("expected ip %q, got %q", ip.Value(), equipment.IP.Value())
	}

	if !equipment.Location.Equal(location) {
		t.Fatalf("expected location %+v, got %+v", location, equipment.Location)
	}
}
