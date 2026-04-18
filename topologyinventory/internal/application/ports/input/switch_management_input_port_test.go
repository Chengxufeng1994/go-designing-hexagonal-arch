package input_test

import (
	"testing"

	inputport "topologyinventory/internal/application/ports/input"
	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
)

// fakeSwitchOutputPort is an in-memory stub for SwitchManagementOutputPort.
type fakeSwitchOutputPort struct {
	switches map[string]entity.Switch
}

func newFakeSwitchOutputPort() *fakeSwitchOutputPort {
	return &fakeSwitchOutputPort{switches: make(map[string]entity.Switch)}
}

func (f *fakeSwitchOutputPort) RetrieveSwitch(id valueobject.ID) (entity.Switch, error) {
	return f.switches[id.String()], nil
}

func TestSwitchManagementInputPortCreateSwitch(t *testing.T) {
	switchType, _ := valueobject.NewSwitchType("layer 2")
	port := inputport.NewSwitchManagementInputPort(newFakeSwitchOutputPort())

	networkSwitch, err := port.CreateSwitch(inputTestVendor(), inputTestModel(), inputTestIP(), inputTestLocation(), switchType)
	if err != nil {
		t.Fatalf("CreateSwitch() error = %v", err)
	}

	if networkSwitch.ID != (valueobject.ID{}) {
		t.Fatalf("expected zero id for newly created switch")
	}
	if networkSwitch.SwitchType != switchType {
		t.Fatalf("expected switch type %s, got %s", switchType.Value(), networkSwitch.SwitchType.Value())
	}
}

func TestSwitchManagementInputPortRetrieveSwitch(t *testing.T) {
	fake := newFakeSwitchOutputPort()
	switchType, _ := valueobject.NewSwitchType("layer 2")
	id := mustInputID(t, "11111111-1111-1111-1111-111111111111")
	stored := entity.NewSwitch(id, valueobject.ID{}, inputTestVendor(), inputTestModel(), inputTestIP(), inputTestLocation(), switchType, nil)
	fake.switches[id.String()] = stored

	port := inputport.NewSwitchManagementInputPort(fake)

	got, err := port.RetrieveSwitch(id)
	if err != nil {
		t.Fatalf("RetrieveSwitch() error = %v", err)
	}
	if got.ID != id {
		t.Fatalf("expected switch id %s, got %s", id, got.ID)
	}
}

func TestSwitchManagementInputPortAddAndRemoveSwitch(t *testing.T) {
	port := inputport.NewSwitchManagementInputPort(newFakeSwitchOutputPort())
	routerIP, _ := valueobject.NewIP("192.168.0.10")
	switchIP, _ := valueobject.NewIP("192.168.0.11")
	switchType, _ := valueobject.NewSwitchType("layer 2")

	edgeRouter := entity.NewEdgeRouter(
		mustInputID(t, "11111111-1111-1111-1111-111111111111"),
		inputTestVendor(), inputTestModel(), routerIP, inputTestLocation(), nil,
	)
	networkSwitch := entity.NewSwitch(
		mustInputID(t, "22222222-2222-2222-2222-222222222222"),
		valueobject.ID{},
		inputTestVendor(), inputTestModel(), switchIP, inputTestLocation(), switchType, nil,
	)

	updatedRouter, err := port.AddSwitchToEdgeRouter(networkSwitch, edgeRouter)
	if err != nil {
		t.Fatalf("AddSwitchToEdgeRouter() error = %v", err)
	}
	if len(updatedRouter.Switches) != 1 {
		t.Fatalf("expected 1 switch, got %d", len(updatedRouter.Switches))
	}

	updatedRouter, err = port.RemoveSwitchFromEdgeRouter(networkSwitch, updatedRouter)
	if err != nil {
		t.Fatalf("RemoveSwitchFromEdgeRouter() error = %v", err)
	}
	if len(updatedRouter.Switches) != 0 {
		t.Fatalf("expected 0 switches, got %d", len(updatedRouter.Switches))
	}
}
