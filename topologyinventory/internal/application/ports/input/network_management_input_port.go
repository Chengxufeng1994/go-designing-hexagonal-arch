package input

import (
	"topologyinventory/internal/application/usecases"
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

var _ usecases.NetworkManagementUseCase = (*NetworkManagementInputPort)(nil)

type NetworkManagementInputPort struct{}

func NewNetworkManagementInputPort() NetworkManagementInputPort {
	return NetworkManagementInputPort{}
}

func (NetworkManagementInputPort) CreateNetwork(
	networkAddress valueobject.IP,
	networkName string,
	networkCIDR int,
) (valueobject.Network, error) {
	return valueobject.NewNetwork(networkAddress, networkName, networkCIDR)
}

func (NetworkManagementInputPort) AddNetworkToSwitch(
	network valueobject.Network,
	networkSwitch entity.Switch,
) entity.Switch {
	networkSwitch.AddNetworkToSwitch(network)
	return networkSwitch
}

func (NetworkManagementInputPort) RemoveNetworkFromSwitch(
	network valueobject.Network,
	networkSwitch entity.Switch,
) entity.Switch {
	networkSwitch.RemoveNetworkFromSwitch(network)
	return networkSwitch
}
