package service

import (
	"topologyinventory/internal/domain/entity"
)

type RouterSearch struct{}

func (rs RouterSearch) RetrieveRouter(
	routers []entity.Router,
	predicate entity.RouterPredicate,
) []entity.Router {
	retrieved := make([]entity.Router, 0)

	for _, router := range routers {
		if predicate(router) {
			retrieved = append(retrieved, router)
		}
	}

	return retrieved
}
