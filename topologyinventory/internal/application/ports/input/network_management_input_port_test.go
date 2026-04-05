package input_test

import (
	"testing"

	inputport "topologyinventory/internal/application/ports/input"
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

func TestNetworkManagementInputPortCreateNetwork(t *testing.T) {
	port := inputport.NewNetworkManagementInputPort()
	ip := mustInputIP(t, "10.0.0.0")

	network, err := port.CreateNetwork(ip, "backbone", 24)
	if err != nil {
		t.Fatalf("CreateNetwork() error = %v", err)
	}

	if network.NetworkAddress != ip {
		t.Fatalf("expected network address %s, got %s", ip.Value(), network.NetworkAddress.Value())
	}
}

func TestNetworkManagementInputPortAddAndRemoveNetwork(t *testing.T) {
	port := inputport.NewNetworkManagementInputPort()
	switchType, _ := valueobject.NewSwitchType("layer 2")
	networkSwitch := entity.NewSwitch(
		mustInputID(t, "11111111-1111-1111-1111-111111111111"),
		inputTestVendor(),
		inputTestModel(),
		inputTestIP(),
		inputTestLocation(),
		switchType,
		nil,
	)
	network, err := valueobject.NewNetwork(mustInputIP(t, "10.0.0.0"), "backbone", 24)
	if err != nil {
		t.Fatalf("NewNetwork() error = %v", err)
	}

	networkSwitch = port.AddNetworkToSwitch(network, networkSwitch)
	if len(networkSwitch.SwitchNetworks) != 1 {
		t.Fatalf("expected 1 network, got %d", len(networkSwitch.SwitchNetworks))
	}

	networkSwitch = port.RemoveNetworkFromSwitch(network, networkSwitch)
	if len(networkSwitch.SwitchNetworks) != 0 {
		t.Fatalf("expected 0 networks, got %d", len(networkSwitch.SwitchNetworks))
	}
}
