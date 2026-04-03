package domain

import "errors"

var (
	ErrInvalidRouterID   = errors.New("invalid router id")
	ErrInvalidRouterType = errors.New("invalid router type")
	ErrRouterNotFound    = errors.New("router not found")
)

type Router struct {
	RouterID   RouterID
	RouterType RouterType
}

func NewRouter(id, routerType string) (Router, error) {
	routerID, err := NewRouterID(id)
	if err != nil {
		return Router{}, err
	}

	normalizedType, err := NewRouterType(routerType)
	if err != nil {
		return Router{}, err
	}

	router := Router{
		RouterID:   routerID,
		RouterType: normalizedType,
	}

	return router, nil
}

func (r Router) IsCore() bool {
	return r.RouterType.Equal(RouterTypeCore)
}

func (r Router) IsEdge() bool {
	return r.RouterType.Equal(RouterTypeEdge)
}

func (r Router) GetRouterID() RouterID {
	return r.RouterID
}

func (r Router) GetRouterType() RouterType {
	return r.RouterType
}

type RouterPredicate func(Router) bool

func FilterRouterByType(routerType RouterType) RouterPredicate {
	if routerType.Equal(RouterTypeCore) {
		return IsCore()
	}

	return IsEdge()
}

func IsCore() RouterPredicate {
	return func(router Router) bool {
		return router.IsCore()
	}
}

func IsEdge() RouterPredicate {
	return func(router Router) bool {
		return router.IsEdge()
	}
}

func RetrieveRouter(routers []Router, predicate RouterPredicate) []Router {
	retrieved := make([]Router, 0)

	for _, router := range routers {
		if predicate(router) {
			retrieved = append(retrieved, router)
		}
	}

	return retrieved
}
