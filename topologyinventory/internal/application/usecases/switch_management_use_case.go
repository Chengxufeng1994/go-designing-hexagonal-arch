package usecases

import (
	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
)

type SwitchManagementUseCase interface {
	CreateSwitch(
		vendor valueobject.Vendor,
		model valueobject.Model,
		ip valueobject.IP,
		location valueobject.Location,
		switchType valueobject.SwitchType,
	) (entity.Switch, error)
	RetrieveSwitch(id valueobject.ID) (entity.Switch, error)
	AddSwitchToEdgeRouter(
		networkSwitch entity.Switch,
		edgeRouter entity.EdgeRouter,
	) (entity.EdgeRouter, error)
	RemoveSwitchFromEdgeRouter(
		networkSwitch entity.Switch,
		edgeRouter entity.EdgeRouter,
	) (entity.EdgeRouter, error)
}
