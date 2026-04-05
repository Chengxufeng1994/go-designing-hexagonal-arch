package entity

import "topologyinventory/internal/domain/valueobject"

type Equipment struct {
	ID       valueobject.ID
	Vendor   valueobject.Vendor
	Model    valueobject.Model
	IP       valueobject.IP
	Location valueobject.Location
}

func NewEquipment(
	id valueobject.ID,
	vendor valueobject.Vendor,
	model valueobject.Model,
	ip valueobject.IP,
	location valueobject.Location,
) Equipment {
	return Equipment{
		ID:       id,
		Vendor:   vendor,
		Model:    model,
		IP:       ip,
		Location: location,
	}
}

func GetVendorPredicate(vendor valueobject.Vendor) Predicate[Equipment] {
	return EqualPredicate(
		func(e Equipment) valueobject.Vendor { return e.Vendor },
		vendor,
	)
}
