package entity

import (
	"errors"

	"topologyinventory/internal/domain/specification"
	"topologyinventory/internal/domain/valueobject"
)

var (
	ErrRouterCountryMismatch = errors.New("router country mismatch")
	ErrRouterIPConflict      = errors.New("router ip conflicts with core router")
	ErrRoutersNotEmpty       = errors.New("child core router still has routers")
	ErrSwitchesNotEmpty      = errors.New("child edge router still has switches")
)

type CoreRouter struct {
	Router
	Routers map[valueobject.ID]Router
}

func NewCoreRouter(
	id valueobject.ID,
	vendor valueobject.Vendor,
	model valueobject.Model,
	ip valueobject.IP,
	location valueobject.Location,
	routers map[valueobject.ID]Router,
) CoreRouter {
	if routers == nil {
		routers = map[valueobject.ID]Router{}
	}

	return CoreRouter{
		Router:  NewRouter(id, vendor, model, ip, location, valueobject.RouterTypeCore),
		Routers: routers,
	}
}

func (r CoreRouter) GetRouters() map[valueobject.ID]Router {
	cloned := make(map[valueobject.ID]Router, len(r.Routers))
	for id, router := range r.Routers {
		cloned[id] = router
	}
	return cloned
}

func (r *CoreRouter) AddRouter(anyRouter Router) error {
	sameCountrySpec := specification.NewSameCountrySpecification(*r)
	if err := sameCountrySpec.Check(anyRouter); err != nil {
		return ErrRouterCountryMismatch
	}

	sameIPSpec := specification.NewSameIPSpecification(*r)
	if err := sameIPSpec.Check(anyRouter); err != nil {
		return ErrRouterIPConflict
	}

	r.Routers[anyRouter.ID] = anyRouter
	return nil
}

func (r *CoreRouter) RemoveRouter(anyRouter any) (Router, error) {
	var routerID valueobject.ID

	switch router := anyRouter.(type) {
	case CoreRouter:
		routerID = router.ID
		emptyRouterSpec := specification.NewEmptyRouterSpecification()
		if err := emptyRouterSpec.Check(router); err != nil {
			return Router{}, ErrRoutersNotEmpty
		}
	case EdgeRouter:
		routerID = router.ID
		emptySwitchSpec := specification.NewEmptySwitchSpecification()
		if err := emptySwitchSpec.Check(router); err != nil {
			return Router{}, ErrSwitchesNotEmpty
		}
	case Router:
		routerID = router.ID
	default:
		return Router{}, nil
	}

	removed := r.Routers[routerID]
	delete(r.Routers, routerID)
	return removed, nil
}
