package mappers

import (
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
	jsondto "topologyinventory/internal/framework/adapters/output/file/json"
)

type RouterJSONFileMapper struct{}

func (RouterJSONFileMapper) ToDomain(routerJSON jsondto.Router) (entity.Router, error) {
	routerID, err := valueobject.NewRouterID(routerJSON.RouterID)
	if err != nil {
		return entity.Router{}, err
	}

	routerType, err := valueobject.NewRouterType(routerJSON.RouterType.Value())
	if err != nil {
		return entity.Router{}, err
	}

	networkSwitch, err := toDomainSwitch(routerJSON.NetworkSwitch)
	if err != nil {
		return entity.Router{}, err
	}

	router := entity.NewRouter(routerType, routerID)
	router.NetworkSwitch = networkSwitch

	return router, nil
}

func (RouterJSONFileMapper) ToJSON(router entity.Router) jsondto.Router {
	return jsondto.Router{
		RouterID:      router.RouterID.String(),
		RouterType:    jsondto.RouterType(router.RouterType.Value()),
		NetworkSwitch: toJSONSwitch(router.NetworkSwitch),
	}
}

func toDomainSwitch(switchJSON jsondto.Switch) (entity.Switch, error) {
	switchID, err := valueobject.NewSwitchID(switchJSON.SwitchID)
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

	return entity.NewSwitch(switchType, switchID, networks, address), nil
}

func toJSONSwitch(networkSwitch entity.Switch) jsondto.Switch {
	networks := networkSwitch.GetNetworks()
	networkJSONs := make([]jsondto.Network, 0, len(networks))
	for _, network := range networks {
		networkJSONs = append(networkJSONs, toJSONNetwork(network))
	}

	return jsondto.Switch{
		SwitchID:   networkSwitch.GetSwitchID().String(),
		SwitchType: jsondto.SwitchType(networkSwitch.GetSwitchType().Value()),
		Networks:   networkJSONs,
		Address:    toJSONIP(networkSwitch.GetAddress()),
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
		Address: toJSONIP(network.Address),
		Name:    network.Name,
		CIDR:    network.Cidr,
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
