package output

import (
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

type RouterNetworkOutputPort interface {
	FetchRouterByID(routerID valueobject.ID) (entity.EdgeRouter, error)
	PersistRouter(router entity.EdgeRouter) error
}
