package usecases

import (
	"davivieira/internal/domain/entity"
	"davivieira/internal/domain/valueobject"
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
