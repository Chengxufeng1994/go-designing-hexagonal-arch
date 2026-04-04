package usecases

import (
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

type RouterNetworkUseCase interface {
	AddNetworkToRouter(
		routerID valueobject.RouterID,
		network valueobject.Network,
	) (entity.Router, error)
	GetRouter(
		routerID valueobject.RouterID,
	) (entity.Router, error)
}
