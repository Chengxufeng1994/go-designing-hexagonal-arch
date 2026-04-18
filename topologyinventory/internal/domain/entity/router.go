package entity

import (
	"fmt"

	"topologyinventory/internal/domain/valueobject"
)

// Router is the base interface for all router entities.
type Router interface {
	Equipment
	GetRouterType() valueobject.RouterType
	ChangeLocation(location valueobject.Location) (Router, error)
}

var (
	_ Router = (*RouterBase)(nil)
	_ Router = (*CoreRouter)(nil)
	_ Router = (*EdgeRouter)(nil)
)

// RouterBase is the concrete base struct embedded by CoreRouter and EdgeRouter.
type RouterBase struct {
	EquipmentBase
	RouterType valueobject.RouterType
}

func (r RouterBase) GetRouterType() valueobject.RouterType { return r.RouterType }

func (r RouterBase) ChangeLocation(location valueobject.Location) (Router, error) {
	r.Location = location
	return r, nil
}

func NewRouter(
	id valueobject.ID,
	vendor valueobject.Vendor,
	model valueobject.Model,
	ip valueobject.IP,
	location valueobject.Location,
	routerType valueobject.RouterType,
) RouterBase {
	return RouterBase{
		EquipmentBase: NewEquipment(id, vendor, model, ip, location),
		RouterType:    routerType,
	}
}

func (r RouterBase) String() string {
	return fmt.Sprintf(
		"Router {\n  routerType = %s\n  routerId = %s\n}",
		r.RouterType.String(),
		r.ID.String(),
	)
}

func GetRouterTypePredicate(routerType valueobject.RouterType) Predicate[RouterBase] {
	return EqualPredicate(
		func(r RouterBase) valueobject.RouterType { return r.RouterType },
		routerType,
	)
}

func GetModelPredicate(model valueobject.Model) Predicate[RouterBase] {
	return EqualPredicate(
		func(r RouterBase) valueobject.Model { return r.Model },
		model,
	)
}

func GetCountryPredicate(location valueobject.Location) Predicate[RouterBase] {
	return EqualPredicate(
		func(r RouterBase) string { return r.Location.Country },
		location.Country,
	)
}
