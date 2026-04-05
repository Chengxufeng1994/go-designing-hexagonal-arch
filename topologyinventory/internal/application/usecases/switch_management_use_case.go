package usecases

import (
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

type SwitchManagementUseCase interface {
	CreateSwitch(
		vendor valueobject.Vendor,
		model valueobject.Model,
		ip valueobject.IP,
		location valueobject.Location,
		switchType valueobject.SwitchType,
	) entity.Switch
	AddSwitchToEdgeRouter(
		networkSwitch entity.Switch,
		edgeRouter entity.EdgeRouter,
	) (entity.EdgeRouter, error)
	RemoveSwitchFromEdgeRouter(
		networkSwitch entity.Switch,
		edgeRouter entity.EdgeRouter,
	) (entity.EdgeRouter, error)
}
