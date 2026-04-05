package input

import (
	"topologyinventory/internal/application/usecases"
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

var _ usecases.SwitchManagementUseCase = (*SwitchManagementInputPort)(nil)

type SwitchManagementInputPort struct{}

func NewSwitchManagementInputPort() SwitchManagementInputPort {
	return SwitchManagementInputPort{}
}

func (SwitchManagementInputPort) CreateSwitch(
	vendor valueobject.Vendor,
	model valueobject.Model,
	ip valueobject.IP,
	location valueobject.Location,
	switchType valueobject.SwitchType,
) entity.Switch {
	return entity.NewSwitch(valueobject.ID{}, vendor, model, ip, location, switchType, nil)
}

func (SwitchManagementInputPort) AddSwitchToEdgeRouter(
	networkSwitch entity.Switch,
	edgeRouter entity.EdgeRouter,
) (entity.EdgeRouter, error) {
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
