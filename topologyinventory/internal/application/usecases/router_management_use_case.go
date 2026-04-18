package usecases

import (
	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
)

type RouterManagementUseCase interface {
	CreateRouter(
		id valueobject.ID,
		vendor valueobject.Vendor,
		model valueobject.Model,
		ip valueobject.IP,
		location valueobject.Location,
		routerType valueobject.RouterType,
	) (entity.Router, error)
	RemoveRouter(id valueobject.ID) (entity.Router, error)
	RetrieveRouter(id valueobject.ID) (entity.Router, error)
	PersistRouter(router entity.Router) (entity.Router, error)
	AddRouterToCoreRouter(
		router entity.Router,
		coreRouter entity.CoreRouter,
	) (entity.CoreRouter, error)
	RemoveRouterFromCoreRouter(
		router entity.Router,
		coreRouter entity.CoreRouter,
	) (entity.Router, error)
	ChangeLocation(router entity.Router, location valueobject.Location) (entity.Router, error)
	GetRouterStatus() string
}
