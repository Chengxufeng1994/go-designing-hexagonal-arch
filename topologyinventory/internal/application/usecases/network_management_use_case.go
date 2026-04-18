package usecases

import (
	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
)

type NetworkManagementUseCase interface {
	CreateNetwork(
		networkAddress valueobject.IP,
		networkName string,
		networkCIDR int,
	) (valueobject.Network, error)
	AddNetworkToSwitch(
		network valueobject.Network,
		networkSwitch entity.Switch,
	) (entity.Switch, error)
	RemoveNetworkFromSwitch(
		networkName string,
		networkSwitch entity.Switch,
	) (entity.Switch, error)
}
