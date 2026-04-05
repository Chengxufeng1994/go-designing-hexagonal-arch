package mappers

import (
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
	jsondto "topologyinventory/internal/framework/adapters/output/file/json"
)

type RouterJSONFileMapper struct{}

func (RouterJSONFileMapper) ToDomain(routerJSON jsondto.Router) (entity.EdgeRouter, error) {
	routerID, err := valueobject.NewID(routerJSON.RouterID)
	if err != nil {
		return entity.EdgeRouter{}, err
	}

	routerType, err := valueobject.NewRouterType(routerJSON.RouterType.Value())
	if err != nil {
		return entity.EdgeRouter{}, err
	}
	switches := make(map[valueobject.ID]entity.Switch, len(routerJSON.Switches))
	for _, switchJSON := range routerJSON.Switches {
		networkSwitch, err := toDomainSwitch(switchJSON)
		if err != nil {
			return entity.EdgeRouter{}, err
		}
		switches[networkSwitch.ID] = networkSwitch
	}

	if !routerType.Equal(valueobject.RouterTypeEdge) {
		return entity.EdgeRouter{}, valueobject.ErrInvalidRouterType
	}

	return entity.NewEdgeRouter(
		routerID,
		valueobject.Vendor(""),
		valueobject.Model(""),
		valueobject.IP{},
		valueobject.Location{},
		switches,
	), nil
}

func (RouterJSONFileMapper) ToJSON(router entity.EdgeRouter) jsondto.Router {
	switches := make([]jsondto.Switch, 0, len(router.Switches))
	for _, networkSwitch := range router.GetSwitches() {
		switches = append(switches, toJSONSwitch(networkSwitch))
	}

	return jsondto.Router{
		RouterID:   router.ID.String(),
		RouterType: jsondto.RouterType(router.RouterType.Value()),
		Switches:   switches,
	}
}

func toDomainSwitch(switchJSON jsondto.Switch) (entity.Switch, error) {
	switchID, err := valueobject.NewID(switchJSON.SwitchID)
	if err != nil {
		return entity.Switch{}, err
	}

	switchType, err := valueobject.NewSwitchType(switchJSON.SwitchType.Value())
	if err != nil {
		return entity.Switch{}, err
	}

	address, err := toDomainIP(switchJSON.Address)
	if err != nil {
		return entity.Switch{}, err
	}

	networks := make([]valueobject.Network, 0, len(switchJSON.Networks))
	for _, networkJSON := range switchJSON.Networks {
		network, err := toDomainNetwork(networkJSON)
		if err != nil {
			return entity.Switch{}, err
		}

		networks = append(networks, network)
	}

	return entity.NewSwitch(switchID, valueobject.Vendor(""), valueobject.Model(""), address, valueobject.Location{}, switchType, networks), nil
}

func toJSONSwitch(networkSwitch entity.Switch) jsondto.Switch {
	networks := networkSwitch.SwitchNetworks
	networkJSONs := make([]jsondto.Network, 0, len(networks))
	for _, network := range networks {
		networkJSONs = append(networkJSONs, toJSONNetwork(network))
	}

	return jsondto.Switch{
		SwitchID:   networkSwitch.ID.String(),
		SwitchType: jsondto.SwitchType(networkSwitch.SwitchType.Value()),
		Networks:   networkJSONs,
		Address:    toJSONIP(networkSwitch.IP),
	}
}

func toDomainNetwork(networkJSON jsondto.Network) (valueobject.Network, error) {
	address, err := toDomainIP(networkJSON.Address)
	if err != nil {
		return valueobject.Network{}, err
	}

	return valueobject.NewNetwork(address, networkJSON.Name, networkJSON.CIDR)
}

func toJSONNetwork(network valueobject.Network) jsondto.Network {
	return jsondto.Network{
		Address: toJSONIP(network.NetworkAddress),
		Name:    network.NetworkName,
		CIDR:    network.NetworkCidr,
	}
}

func toDomainIP(ipJSON jsondto.IP) (valueobject.IP, error) {
	return valueobject.NewIP(ipJSON.Address)
}

func toJSONIP(ip valueobject.IP) jsondto.IP {
	return jsondto.IP{
		Address:  ip.Value(),
		Protocol: jsondto.Protocol(ip.Protocol.Value()),
	}
}
