package entity

import (
	"fmt"

	"topologyinventory/internal/domain/valueobject"
)

type Router struct {
	Equipment
	RouterType valueobject.RouterType
}

func NewRouter(
	id valueobject.ID,
	vendor valueobject.Vendor,
	model valueobject.Model,
	ip valueobject.IP,
	location valueobject.Location,
	routerType valueobject.RouterType,
) Router {
	return Router{
		Equipment:  NewEquipment(id, vendor, model, ip, location),
		RouterType: routerType,
	}
}

func (r Router) String() string {
	return fmt.Sprintf(
		"Router {\n  routerType = %s\n  routerId = %s\n}",
		r.RouterType.String(),
		r.ID.String(),
	)
}

func GetRouterTypePredicate(routerType valueobject.RouterType) Predicate[Router] {
	return EqualPredicate(
		func(r Router) valueobject.RouterType { return r.RouterType },
		routerType,
	)
}

func GetModelPredicate(model valueobject.Model) Predicate[Router] {
	return EqualPredicate(
		func(r Router) valueobject.Model { return r.Model },
		model,
	)
}

func GetCountryPredicate(location valueobject.Location) Predicate[Router] {
	return EqualPredicate(
		func(r Router) string { return r.Location.Country },
		location.Country,
	)
}
