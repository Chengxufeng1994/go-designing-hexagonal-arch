package input

import (
	outputport "topologyinventory/internal/application/ports/output"
	"topologyinventory/internal/application/usecases"
	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
)

var _ usecases.SwitchManagementUseCase = (*SwitchManagementInputPort)(nil)

type SwitchManagementInputPort struct {
	outputPort outputport.SwitchManagementOutputPort
}

func NewSwitchManagementInputPort(
	outputPort outputport.SwitchManagementOutputPort,
) SwitchManagementInputPort {
	return SwitchManagementInputPort{outputPort: outputPort}
}

func (SwitchManagementInputPort) CreateSwitch(
	vendor valueobject.Vendor,
	model valueobject.Model,
	ip valueobject.IP,
	location valueobject.Location,
	switchType valueobject.SwitchType,
) (entity.Switch, error) {
	return entity.NewSwitch(
		valueobject.ID{},
		valueobject.ID{},
		vendor,
		model,
		ip,
		location,
		switchType,
		nil,
	), nil
}

func (p SwitchManagementInputPort) RetrieveSwitch(id valueobject.ID) (entity.Switch, error) {
	return p.outputPort.RetrieveSwitch(id)
}

func (SwitchManagementInputPort) AddSwitchToEdgeRouter(
	networkSwitch entity.Switch,
	edgeRouter entity.EdgeRouter,
) (entity.EdgeRouter, error) {
	networkSwitch.SetRouterID(edgeRouter.GetID())
	err := edgeRouter.AddSwitch(networkSwitch)
	return edgeRouter, err
}

func (SwitchManagementInputPort) RemoveSwitchFromEdgeRouter(
	networkSwitch entity.Switch,
	edgeRouter entity.EdgeRouter,
) (entity.EdgeRouter, error) {
	_, err := edgeRouter.RemoveSwitch(networkSwitch)
	return edgeRouter, err
}
