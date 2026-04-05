package service_test

import (
	"testing"

	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/service"
	"topologyinventory/internal/domain/valueobject"
)

func TestFilterAndRetrieveSwitches(t *testing.T) {
	layer2Type, _ := valueobject.NewSwitchType("layer 2")
	layer3Type, _ := valueobject.NewSwitchType("layer 3")
	otherIP, _ := valueobject.NewIP("192.168.0.11")

	switchID1, _ := valueobject.NewID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	switchID2, _ := valueobject.NewID("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")

	switches := []entity.Switch{
		entity.NewSwitch(
			switchID1,
			serviceTestVendor(),
			serviceTestModel(),
			serviceTestIP(),
			serviceTestLocation(),
			layer2Type,
			nil,
		),
		entity.NewSwitch(
			switchID2,
			serviceTestVendor(),
			serviceTestModel(),
			otherIP,
			serviceTestLocation(),
			layer3Type,
			nil,
		),
	}

	retrieved := service.FilterAndRetrieveSwitches(
		switches,
		entity.GetSwitchTypePredicate(layer2Type),
	)

	if len(retrieved) != 1 {
		t.Fatalf("expected 1 switch, got %d", len(retrieved))
	}

	if retrieved[0].ID != switchID1 {
		t.Fatalf("expected switch %s, got %s", switchID1.String(), retrieved[0].ID.String())
	}
}

func TestFindSwitchByID(t *testing.T) {
	switchID1, _ := valueobject.NewID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	switchID2, _ := valueobject.NewID("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")
	missingID, _ := valueobject.NewID("cccccccc-cccc-cccc-cccc-cccccccccccc")

	layer2Type, _ := valueobject.NewSwitchType("layer 2")
	layer3Type, _ := valueobject.NewSwitchType("layer 3")
	otherIP, _ := valueobject.NewIP("192.168.0.11")

	switches := map[valueobject.ID]entity.Switch{
		switchID1: entity.NewSwitch(
			switchID1,
			serviceTestVendor(),
			serviceTestModel(),
			serviceTestIP(),
			serviceTestLocation(),
			layer2Type,
			nil,
		),
		switchID2: entity.NewSwitch(
			switchID2,
			serviceTestVendor(),
			serviceTestModel(),
			otherIP,
			serviceTestLocation(),
			layer3Type,
			nil,
		),
	}

	networkSwitch, ok := service.FindSwitchByID(switches, switchID2)
	if !ok {
		t.Fatalf("expected switch to be found")
	}

	if networkSwitch.ID != switchID2 {
		t.Fatalf("expected switch %s, got %s", switchID2.String(), networkSwitch.ID.String())
	}

	_, ok = service.FindSwitchByID(switches, missingID)
	if ok {
		t.Fatalf("expected missing switch lookup to fail")
	}
}
