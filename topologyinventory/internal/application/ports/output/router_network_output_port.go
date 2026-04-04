package output

import (
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

type RouterNetworkOutputPort interface {
	FetchRouterByID(routerID valueobject.RouterID) (entity.Router, error)
	PersistRouter(router entity.Router) error
}
