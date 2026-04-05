package specification_test

import (
	"testing"

	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/specification"
	"topologyinventory/internal/domain/valueobject"
)

func TestSpecifications(t *testing.T) {
	switchWithOneNetwork := testSwitchWithNetworks(t, []valueobject.Network{
		mustNetwork(t, "10.0.0.0", "backbone", 24),
	})
	switchWithManyNetworks := testSwitchWithNetworks(t, []valueobject.Network{
		mustNetwork(t, "10.0.0.0", "backbone", 24),
		mustNetwork(t, "10.0.1.0", "branch", 24),
		mustNetwork(t, "10.0.2.0", "n2", 24),
		mustNetwork(t, "10.0.3.0", "n3", 24),
		mustNetwork(t, "10.0.4.0", "n4", 24),
		mustNetwork(t, "10.0.5.0", "n5", 24),
		mustNetwork(t, "10.0.6.0", "n6", 24),
	})

	routerID, _ := valueobject.NewID("11111111-1111-1111-1111-111111111111")
	edgeRouter := entity.NewRouter(
		routerID,
		specTestVendor(),
		specTestModel(),
		specTestIP(),
		specTestLocation(),
		valueobject.RouterTypeEdge,
	)

	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "cidr specification",
			run: func(t *testing.T) {
				spec := specification.NewCIDRSpecification()
				if !spec.IsSatisfiedBy(24) || !spec.IsSatisfiedBy(8) || spec.IsSatisfiedBy(7) {
					t.Fatalf("unexpected cidr result")
				}
			},
		},
		{
			name: "network amount specification",
			run: func(t *testing.T) {
				spec := specification.NewNetworkAmountSpecification()
				if !spec.IsSatisfiedBy(switchWithOneNetwork) {
					t.Fatalf("expected switch with one network to satisfy specification")
				}
				if spec.IsSatisfiedBy(switchWithManyNetworks) {
					t.Fatalf("expected switch with too many networks to fail specification")
				}
			},
		},
		{
			name: "network availability specification",
			run: func(t *testing.T) {
				address2, _ := valueobject.NewIP("10.0.1.0")
				address1, _ := valueobject.NewIP("10.0.0.0")
				spec := specification.NewNetworkAvailabilitySpecification(address2, "branch", 24)
				duplicateSpec := specification.NewNetworkAvailabilitySpecification(address1, "backbone", 24)

				if !spec.IsSatisfiedBy(switchWithOneNetwork) {
					t.Fatalf("expected new network to be available")
				}
				if duplicateSpec.IsSatisfiedBy(switchWithOneNetwork) {
					t.Fatalf("expected duplicate network to be unavailable")
				}
			},
		},
		{
			name: "router type specification",
			run: func(t *testing.T) {
				spec := specification.NewRouterTypeSpecification()
				if !spec.IsSatisfiedBy(edgeRouter) {
					t.Fatalf("expected edge router to satisfy specification")
				}
			},
		},
		{
			name: "same country specification",
			run: func(t *testing.T) {
				spec := specification.NewSameCountrySpecification(edgeRouter)
				sameCountrySwitch := testSwitchWithNetworks(t, nil)
				differentCountrySwitch := entity.NewSwitch(
					sameCountrySwitch.ID,
					specTestVendor(),
					specTestModel(),
					sameCountrySwitch.IP,
					valueobject.NewLocation("1 Main St", "Tokyo", "Tokyo", 100, "Japan", 35.6764, 139.6500),
					sameCountrySwitch.SwitchType,
					nil,
				)

				if !spec.IsSatisfiedBy(sameCountrySwitch) {
					t.Fatalf("expected same country switch to satisfy specification")
				}

				if spec.IsSatisfiedBy(differentCountrySwitch) {
					t.Fatalf("expected different country switch to fail specification")
				}
			},
		},
		{
			name: "same ip specification",
			run: func(t *testing.T) {
				spec := specification.NewSameIPSpecification(edgeRouter)
				otherIP, _ := valueobject.NewIP("192.168.0.11")
				differentIPSwitch := entity.NewSwitch(
					entityTestID(),
					specTestVendor(),
					specTestModel(),
					otherIP,
					specTestLocation(),
					testSwitchWithNetworks(t, nil).SwitchType,
					nil,
				)
				sameIPSwitch := entity.NewSwitch(
					entityTestID(),
					specTestVendor(),
					specTestModel(),
					edgeRouter.IP,
					specTestLocation(),
					testSwitchWithNetworks(t, nil).SwitchType,
					nil,
				)

				if !spec.IsSatisfiedBy(differentIPSwitch) {
					t.Fatalf("expected different ip switch to satisfy specification")
				}

				if spec.IsSatisfiedBy(sameIPSwitch) {
					t.Fatalf("expected same ip switch to fail specification")
				}
			},
		},
		{
			name: "empty network specification",
			run: func(t *testing.T) {
				spec := specification.NewEmptyNetworkSpecification()
				if !spec.IsSatisfiedBy(testSwitchWithNetworks(t, nil)) {
					t.Fatalf("expected empty switch to satisfy specification")
				}
				if spec.IsSatisfiedBy(testSwitchWithNetworks(t, []valueobject.Network{mustNetwork(t, "10.0.0.0", "n1", 24)})) {
					t.Fatalf("expected switch with networks to fail specification")
				}
			},
		},
		{
			name: "empty router specification",
			run: func(t *testing.T) {
				spec := specification.NewEmptyRouterSpecification()
				coreRouter := entity.NewCoreRouter(
					routerID,
					specTestVendor(),
					specTestModel(),
					specTestIP(),
					specTestLocation(),
					map[valueobject.ID]entity.Router{},
				)
				if !spec.IsSatisfiedBy(coreRouter) {
					t.Fatalf("expected empty core router to satisfy specification")
				}
				coreRouter.Routers[entityTestID()] = edgeRouter
				if spec.IsSatisfiedBy(coreRouter) {
					t.Fatalf("expected core router with children to fail specification")
				}
			},
		},
		{
			name: "empty switch specification",
			run: func(t *testing.T) {
				spec := specification.NewEmptySwitchSpecification()
				emptyEdgeRouter := entity.NewEdgeRouter(
					routerID,
					specTestVendor(),
					specTestModel(),
					specTestIP(),
					specTestLocation(),
					map[valueobject.ID]entity.Switch{},
				)
				if !spec.IsSatisfiedBy(emptyEdgeRouter) {
					t.Fatalf("expected edge router without switches to satisfy specification")
				}
				emptyEdgeRouter.Switches[entityTestID()] = testSwitchWithNetworks(t, nil)
				if spec.IsSatisfiedBy(emptyEdgeRouter) {
					t.Fatalf("expected edge router with switch to fail specification")
				}
			},
		},
		{
			name: "and specification on switch",
			run: func(t *testing.T) {
				address2, _ := valueobject.NewIP("10.0.1.0")
				amountSpec := specification.NewNetworkAmountSpecification()
				availabilitySpec := specification.NewNetworkAvailabilitySpecification(address2, "branch", 24)
				combined := amountSpec.And(availabilitySpec)

				if !combined.IsSatisfiedBy(switchWithOneNetwork) {
					t.Fatalf("expected combined specification to pass")
				}
				if combined.IsSatisfiedBy(switchWithManyNetworks) {
					t.Fatalf("expected combined specification to fail")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func testSwitchWithNetworks(t *testing.T, networks []valueobject.Network) entity.Switch {
	t.Helper()
	switchType, _ := valueobject.NewSwitchType("layer 2")
	switchID, _ := valueobject.NewID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	switchAddress, _ := valueobject.NewIP("192.168.0.10")

	return entity.NewSwitch(
		switchID,
		specTestVendor(),
		specTestModel(),
		switchAddress,
		specTestLocation(),
		switchType,
		networks,
	)
}

func entityTestID() valueobject.ID {
	id, _ := valueobject.NewID("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")
	return id
}

func mustNetwork(t *testing.T, address, name string, cidr int) valueobject.Network {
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
