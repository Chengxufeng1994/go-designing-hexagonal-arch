package usecases

import (
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

type RouterManagementUseCase interface {
	CreateRouter(
		vendor valueobject.Vendor,
		model valueobject.Model,
		ip valueobject.IP,
		location valueobject.Location,
		routerType valueobject.RouterType,
	) entity.Router
	AddRouterToCoreRouter(
		router entity.Router,
		coreRouter entity.CoreRouter,
	) (entity.CoreRouter, error)
	RemoveRouterFromCoreRouter(
		router entity.Router,
		coreRouter entity.CoreRouter,
	) (entity.Router, error)
	RetrieveRouter(id valueobject.ID) (entity.Router, error)
	PersistRouter(router entity.Router) (entity.Router, error)
}
