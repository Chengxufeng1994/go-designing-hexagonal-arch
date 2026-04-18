package entity

import (
	"errors"
	"maps"

	"topologyinventory/internal/domain/inventorycore/specification"
	"topologyinventory/internal/domain/valueobject"
)

var (
	ErrRouterCountryMismatch = errors.New("router country mismatch")
	ErrRouterIPConflict      = errors.New("router ip conflicts with core router")
	ErrRoutersNotEmpty       = errors.New("child core router still has routers")
	ErrSwitchesNotEmpty      = errors.New("child edge router still has switches")
	ErrRouterLocationCountry = errors.New("router location country is not allowed")
)

type CoreRouter struct {
	RouterBase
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
		RouterBase: NewRouter(id, vendor, model, ip, location, valueobject.RouterTypeCore),
		Routers:    routers,
	}
}

func (r CoreRouter) GetRouterCount() int {
	return len(r.Routers)
}

func (r CoreRouter) GetRouters() map[valueobject.ID]Router {
	cloned := make(map[valueobject.ID]Router, len(r.Routers))
	maps.Copy(cloned, r.Routers)
	return cloned
}

func (r *CoreRouter) AddRouter(anyRouter Router) error {
	sameCountrySpec := specification.NewSameCountrySpecification(*r)
	sameIPSpec := specification.NewSameIPSpecification(*r)

	if err := sameCountrySpec.Check(anyRouter); err != nil {
		return ErrRouterCountryMismatch
	}

	if err := sameIPSpec.Check(anyRouter); err != nil {
		return ErrRouterIPConflict
	}

	r.Routers[anyRouter.GetID()] = anyRouter
	return nil
}

func (r *CoreRouter) RemoveRouter(anyRouter Router) (Router, error) {
	emptyRouterSpec := specification.NewEmptyRouterSpecification()
	emptySwitchSpec := specification.NewEmptySwitchSpecification()

	switch router := anyRouter.(type) {
	case CoreRouter:
		if err := emptyRouterSpec.Check(router); err != nil {
			return nil, ErrRoutersNotEmpty
		}
	case EdgeRouter:
		if err := emptySwitchSpec.Check(router); err != nil {
			return nil, ErrSwitchesNotEmpty
		}
	default:
		return nil, nil
	}

	removed := r.Routers[anyRouter.GetID()]
	delete(r.Routers, anyRouter.GetID())
	return removed, nil
}

func (r CoreRouter) ChangeLocation(location valueobject.Location) (Router, error) {
	allowedCountrySpec := specification.NewAllowedCountrySpecification()
	if err := allowedCountrySpec.Check(location); err != nil {
		return nil, ErrRouterLocationCountry
	}

	r.Location = location
	return r, nil
}
