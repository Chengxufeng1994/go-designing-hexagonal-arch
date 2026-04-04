package specification_test

import (
	"testing"

	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/specification"
	"topologyinventory/internal/domain/valueobject"
)

func TestSpecifications(t *testing.T) {
	edgeType, _ := valueobject.NewRouterType("EDGE")
	switchType, _ := valueobject.NewSwitchType("layer 2")
	switchID, _ := valueobject.NewSwitchID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	switchAddress, _ := valueobject.NewIP("192.168.0.10")
	routerID, _ := valueobject.NewRouterID("11111111-1111-1111-1111-111111111111")
	address1, _ := valueobject.NewIP("10.0.0.0")
	address2, _ := valueobject.NewIP("10.0.1.0")
	existingNetwork, _ := valueobject.NewNetwork(address1, "backbone", 24)
	newNetwork, _ := valueobject.NewNetwork(address2, "branch", 24)

	routerWithOneNetwork := entity.NewRouter(edgeType, routerID)
	routerWithOneNetwork.NetworkSwitch = entity.NewSwitch(
		switchType,
		switchID,
		[]valueobject.Network{existingNetwork},
		switchAddress,
	)

	routerWithManyNetworks := entity.NewRouter(edgeType, routerID)
	routerWithManyNetworks.NetworkSwitch = entity.NewSwitch(
		switchType,
		switchID,
		[]valueobject.Network{
			existingNetwork,
			newNetwork,
			mustNetwork(t, "10.0.2.0", "n2", 24),
			mustNetwork(t, "10.0.3.0", "n3", 24),
			mustNetwork(t, "10.0.4.0", "n4", 24),
			mustNetwork(t, "10.0.5.0", "n5", 24),
			mustNetwork(t, "10.0.6.0", "n6", 24),
		},
		switchAddress,
	)

	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "cidr specification",
			run: func(t *testing.T) {
				spec := specification.NewCIDRSpecification()

				if !spec.IsSatisfiedBy(24) {
					t.Fatalf("expected cidr 24 to satisfy specification")
				}

				if !spec.IsSatisfiedBy(8) {
					t.Fatalf("expected cidr 8 to satisfy specification")
				}

				if spec.IsSatisfiedBy(7) {
					t.Fatalf("expected cidr 7 to fail specification")
				}
			},
		},
		{
			name: "network amount specification",
			run: func(t *testing.T) {
				spec := specification.NewNetworkAmountSpecification()

				if !spec.IsSatisfiedBy(routerWithOneNetwork) {
					t.Fatalf("expected router with one network to satisfy specification")
				}

				if spec.IsSatisfiedBy(routerWithManyNetworks) {
					t.Fatalf("expected router with too many networks to fail specification")
				}
			},
		},
		{
			name: "network availability specification",
			run: func(t *testing.T) {
				spec := specification.NewNetworkAvailabilitySpecification(address2, "branch", 24)
				duplicateSpec := specification.NewNetworkAvailabilitySpecification(
					address1,
					"backbone",
					24,
				)

				if !spec.IsSatisfiedBy(routerWithOneNetwork) {
					t.Fatalf("expected new network to be available")
				}

				if duplicateSpec.IsSatisfiedBy(routerWithOneNetwork) {
					t.Fatalf("expected duplicate network to be unavailable")
				}
			},
		},
		{
			name: "router type specification",
			run: func(t *testing.T) {
				spec := specification.NewRouterTypeSpecification()

				if !spec.IsSatisfiedBy(routerWithOneNetwork) {
					t.Fatalf("expected edge router to satisfy specification")
				}
			},
		},
		{
			name: "and specification",
			run: func(t *testing.T) {
				amountSpec := specification.NewNetworkAmountSpecification()
				typeSpec := specification.NewRouterTypeSpecification()
				combined := amountSpec.And(typeSpec)

				if !combined.IsSatisfiedBy(routerWithOneNetwork) {
					t.Fatalf("expected combined specification to pass")
				}

				if combined.IsSatisfiedBy(routerWithManyNetworks) {
					t.Fatalf("expected combined specification to fail")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t)
		})
	}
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
