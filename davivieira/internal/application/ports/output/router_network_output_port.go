package output

import (
	"davivieira/internal/domain/entity"
	"davivieira/internal/domain/valueobject"
)

type RouterNetworkOutputPort interface {
	FetchRouterByID(routerID valueobject.RouterID) (entity.Router, error)
	PersistRouter(router entity.Router) error
}
