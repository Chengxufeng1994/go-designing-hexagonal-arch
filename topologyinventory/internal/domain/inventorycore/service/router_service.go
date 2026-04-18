package service

import (
	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
)

func FilterAndRetrieveRouters(
	routers []entity.Router,
	routerPredicate entity.Predicate[entity.Router],
) []entity.Router {
	retrieved := make([]entity.Router, 0)

	for _, router := range routers {
		if routerPredicate(router) {
			retrieved = append(retrieved, router)
		}
	}

	return retrieved
}

func FindRouterByID(
	routers map[valueobject.ID]entity.Router,
	id valueobject.ID,
) (entity.Router, bool) {
	router, ok := routers[id]
	return router, ok
}
