package input_test

import (
	"testing"

	inputport "topologyinventory/internal/application/ports/input"
	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
)

// buildNetworkTestFixture wires an EdgeRouter with one Switch and returns the
// port under test together with the edge router ID and the switch.
func buildNetworkTestFixture(t *testing.T) (
	port inputport.NetworkManagementInputPort,
	fake *fakeRouterOutputPort,
	edgeRouterID valueobject.ID,
	networkSwitch entity.Switch,
) {
	t.Helper()

	fake = newFakeRouterOutputPort()
	port = inputport.NewNetworkManagementInputPort(fake)

	edgeRouterID = mustInputID(t, "11111111-1111-1111-1111-111111111111")
	switchID := mustInputID(t, "22222222-2222-2222-2222-222222222222")
	switchType, _ := valueobject.NewSwitchType("layer 2")
	switchIP, _ := valueobject.NewIP("192.168.0.11")

	networkSwitch = entity.NewSwitch(
		switchID,
		edgeRouterID,
		inputTestVendor(), inputTestModel(), switchIP, inputTestLocation(), switchType, nil,
	)

	edgeRouter := entity.NewEdgeRouter(
		edgeRouterID,
		inputTestVendor(), inputTestModel(), inputTestIP(), inputTestLocation(),
		map[valueobject.ID]entity.Switch{switchID: networkSwitch},
	)
	fake.edges[edgeRouterID.String()] = edgeRouter

	return port, fake, edgeRouterID, networkSwitch
}

func TestNetworkManagementInputPortCreateNetwork(t *testing.T) {
	fake := newFakeRouterOutputPort()
	port := inputport.NewNetworkManagementInputPort(fake)
	ip := mustInputIP(t, "10.0.0.0")

	network, err := port.CreateNetwork(ip, "backbone", 24)
	if err != nil {
		t.Fatalf("CreateNetwork() error = %v", err)
	}
	if network.NetworkAddress != ip {
		t.Fatalf("expected network address %s, got %s", ip.Value(), network.NetworkAddress.Value())
	}
}

func TestNetworkManagementInputPortAddNetwork(t *testing.T) {
	port, fake, edgeRouterID, networkSwitch := buildNetworkTestFixture(t)

	networkIP := mustInputIP(t, "10.0.0.0")
	network, err := valueobject.NewNetwork(networkIP, "backbone", 24)
	if err != nil {
		t.Fatalf("NewNetwork() error = %v", err)
	}

	updatedSwitch, err := port.AddNetworkToSwitch(network, networkSwitch)
	if err != nil {
		t.Fatalf("AddNetworkToSwitch() error = %v", err)
	}
	if len(updatedSwitch.SwitchNetworks) != 1 {
		t.Fatalf("expected 1 network, got %d", len(updatedSwitch.SwitchNetworks))
	}

	// Verify the EdgeRouter was persisted with the updated switch.
	persisted := fake.edges[edgeRouterID.String()]
	if sw, ok := persisted.Switches[networkSwitch.ID]; !ok || len(sw.SwitchNetworks) != 1 {
		t.Fatal("expected persisted edge router to contain the updated switch with 1 network")
	}
}

func TestNetworkManagementInputPortRemoveNetwork(t *testing.T) {
	port, fake, edgeRouterID, networkSwitch := buildNetworkTestFixture(t)

	// First add a network so there is something to remove.
	networkIP := mustInputIP(t, "10.0.0.0")
	network, _ := valueobject.NewNetwork(networkIP, "backbone", 24)
	if _, err := port.AddNetworkToSwitch(network, networkSwitch); err != nil {
		t.Fatalf("AddNetworkToSwitch() error = %v", err)
	}

	// Re-read the switch from the fake store so it reflects the added network.
	updatedEdge := fake.edges[edgeRouterID.String()]
	switchWithNetwork := updatedEdge.Switches[networkSwitch.ID]

	updatedSwitch, err := port.RemoveNetworkFromSwitch("backbone", switchWithNetwork)
	if err != nil {
		t.Fatalf("RemoveNetworkFromSwitch() error = %v", err)
	}
	if len(updatedSwitch.SwitchNetworks) != 0 {
		t.Fatalf("expected 0 networks, got %d", len(updatedSwitch.SwitchNetworks))
	}
}

// mustInputIP is a test helper for IP creation.
func mustInputIP(t *testing.T, addr string) valueobject.IP {
	t.Helper()
	ip, err := valueobject.NewIP(addr)
	if err != nil {
		t.Fatal(err)
	}
	return ip
}
