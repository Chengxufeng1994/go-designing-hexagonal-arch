package mappers_test

import (
	"testing"

	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
	jsondto "topologyinventory/internal/framework/adapters/output/file/json"
	"topologyinventory/internal/framework/adapters/output/file/mappers"
)

func TestRouterJSONFileMapperToDomain(t *testing.T) {
	routerJSON := jsondto.Router{
		RouterID:   "ca23800e-9b5a-11eb-a8b3-0242ac130003",
		RouterType: jsondto.RouterType("EDGE"),
		Switches: []jsondto.Switch{
			{
				SwitchID:   "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
				SwitchType: jsondto.SwitchType("LAYER 3"),
				Address: jsondto.IP{
					Address:  "9.0.0.9",
					Protocol: jsondto.Protocol("IPv4"),
				},
				Networks: []jsondto.Network{
					{
						Address: jsondto.IP{
							Address:  "10.0.0.0",
							Protocol: jsondto.Protocol("IPv4"),
						},
						Name: "HR",
						CIDR: 8,
					},
				},
			},
		},
	}

	router, err := mappers.RouterJSONFileMapper{}.ToDomain(routerJSON)
	if err != nil {
		t.Fatalf("ToDomain() error = %v", err)
	}

	if router.ID.String() != "ca23800e-9b5a-11eb-a8b3-0242ac130003" {
		t.Fatalf("unexpected router id %q", router.ID.String())
	}

	if router.RouterType.Value() != "EDGE" {
		t.Fatalf("unexpected router type %q", router.RouterType.Value())
	}

	networkSwitch := onlyMappedSwitch(t, router)

	if len(networkSwitch.SwitchNetworks) != 1 {
		t.Fatalf("expected 1 network, got %d", len(networkSwitch.SwitchNetworks))
	}

	if networkSwitch.SwitchNetworks[0].NetworkAddress.Value() != "10.0.0.0" {
		t.Fatalf("unexpected network address %q", networkSwitch.SwitchNetworks[0].NetworkAddress.Value())
	}
}

func onlyMappedSwitch(t *testing.T, router entity.EdgeRouter) entity.Switch {
	t.Helper()
	for _, networkSwitch := range router.Switches {
		return networkSwitch
	}

	t.Fatalf("expected one switch")
	return entity.Switch{}
}

func TestRouterJSONFileMapperToJSON(t *testing.T) {
	routerID, _ := valueobject.NewID("ca23800e-9b5a-11eb-a8b3-0242ac130003")
	switchType, _ := valueobject.NewSwitchType("layer 3")
	switchID, _ := valueobject.NewID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	switchAddress, _ := valueobject.NewIP("9.0.0.9")
	networkAddress, _ := valueobject.NewIP("10.0.0.0")
	network, _ := valueobject.NewNetwork(networkAddress, "HR", 8)

	router := entity.NewEdgeRouter(
		routerID,
		mapperTestVendor(),
		mapperTestModel(),
		mapperTestIP(),
		mapperTestLocation(),
		map[valueobject.ID]entity.Switch{
			switchID: entity.NewSwitch(
				switchID,
				mapperTestVendor(),
				mapperTestModel(),
				switchAddress,
				mapperTestLocation(),
				switchType,
				[]valueobject.Network{network},
			),
		},
	)

	routerJSON := mappers.RouterJSONFileMapper{}.ToJSON(router)

	if routerJSON.RouterID != "ca23800e-9b5a-11eb-a8b3-0242ac130003" {
		t.Fatalf("unexpected router id %q", routerJSON.RouterID)
	}

	if routerJSON.RouterType.Value() != "EDGE" {
		t.Fatalf("unexpected router type %q", routerJSON.RouterType.Value())
	}

	if len(routerJSON.Switches) != 1 {
		t.Fatalf("expected 1 switch, got %d", len(routerJSON.Switches))
	}

	if routerJSON.Switches[0].Address.Address != "9.0.0.9" {
		t.Fatalf("unexpected switch address %q", routerJSON.Switches[0].Address.Address)
	}

	if got := len(routerJSON.Switches[0].Networks); got != 1 {
		t.Fatalf("expected 1 network, got %d", got)
	}

	if routerJSON.Switches[0].Networks[0].CIDR != 8 {
		t.Fatalf("unexpected cidr %d", routerJSON.Switches[0].Networks[0].CIDR)
	}
}
