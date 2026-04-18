package input

import (
	"errors"

	"topologyinventory/internal/application/ports/output"
	"topologyinventory/internal/application/usecases"
	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/inventorycore/service"
	"topologyinventory/internal/domain/valueobject"
)

var _ usecases.NetworkManagementUseCase = (*NetworkManagementInputPort)(nil)

var errNetworkNotFound = errors.New("network not found in switch")

type NetworkManagementInputPort struct {
	routerManagementOutputPort output.RouterManagementOutputPort
}

func NewNetworkManagementInputPort(
	routerManagementOutputPort output.RouterManagementOutputPort,
) NetworkManagementInputPort {
	return NetworkManagementInputPort{
		routerManagementOutputPort: routerManagementOutputPort,
	}
}

func (NetworkManagementInputPort) CreateNetwork(
	networkAddress valueobject.IP, networkName string, networkCIDR int,
) (valueobject.Network, error) {
	return valueobject.NewNetwork(networkAddress, networkName, networkCIDR)
}

func (p NetworkManagementInputPort) AddNetworkToSwitch(
	network valueobject.Network, networkSwitch entity.Switch,
) (entity.Switch, error) {
	routerID := networkSwitch.RouterID
	switchID := networkSwitch.ID

	raw, err := p.routerManagementOutputPort.RetrieveRouter(routerID)
	if err != nil {
		return entity.Switch{}, err
	}
	edgeRouter, ok := raw.(entity.EdgeRouter)
	if !ok {
		return entity.Switch{}, errors.New("router is not an edge router")
	}

	switchToAddNetwork, ok := edgeRouter.Switches[switchID]
	if !ok {
		return entity.Switch{}, errors.New("switch not found in edge router")
	}

	switchToAddNetwork.AddNetworkToSwitch(network)
	edgeRouter.Switches[networkSwitch.ID] = switchToAddNetwork

	if _, err := p.routerManagementOutputPort.PersistRouter(edgeRouter); err != nil {
		return entity.Switch{}, err
	}

	return switchToAddNetwork, nil
}

func (p NetworkManagementInputPort) RemoveNetworkFromSwitch(
	networkName string, networkSwitch entity.Switch,
) (entity.Switch, error) {
	routerID := networkSwitch.RouterID
	switchID := networkSwitch.ID

	raw, err := p.routerManagementOutputPort.RetrieveRouter(routerID)
	if err != nil {
		return entity.Switch{}, err
	}
	edgeRouter, ok := raw.(entity.EdgeRouter)
	if !ok {
		return entity.Switch{}, errors.New("router is not an edge router")
	}

	switchToRemoveNetwork, ok := edgeRouter.Switches[switchID]
	if !ok {
		return entity.Switch{}, errors.New("switch not found in edge router")
	}

	networkNamePredicate := entity.GetNetworkNamePredicate(networkName)
	network, ok := service.FindNetwork(switchToRemoveNetwork.SwitchNetworks, networkNamePredicate)
	if !ok {
		return entity.Switch{}, errNetworkNotFound
	}

	switchToRemoveNetwork.RemoveNetworkFromSwitch(network)
	edgeRouter.Switches[networkSwitch.ID] = switchToRemoveNetwork

	if _, err := p.routerManagementOutputPort.PersistRouter(edgeRouter); err != nil {
		return entity.Switch{}, err
	}

	return switchToRemoveNetwork, nil
}
