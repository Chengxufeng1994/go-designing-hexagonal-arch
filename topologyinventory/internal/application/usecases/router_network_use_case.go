package usecases

import (
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

type RouterNetworkUseCase interface {
	AddNetworkToRouter(
		routerID valueobject.ID,
		network valueobject.Network,
	) (entity.EdgeRouter, error)
	GetRouter(
		routerID valueobject.ID,
	) (entity.EdgeRouter, error)
}
