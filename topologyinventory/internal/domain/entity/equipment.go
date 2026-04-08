package entity

import "topologyinventory/internal/domain/valueobject"

// Equipment is the base interface for all network equipment entities.
type Equipment interface {
	GetID() valueobject.ID
	GetVendor() valueobject.Vendor
	GetModel() valueobject.Model
	GetIP() valueobject.IP
	GetLocation() valueobject.Location
}

// EquipmentBase is the concrete base struct embedded by all equipment entities.
type EquipmentBase struct {
	ID       valueobject.ID
	Vendor   valueobject.Vendor
	Model    valueobject.Model
	IP       valueobject.IP
	Location valueobject.Location
}

func (e EquipmentBase) GetID() valueobject.ID             { return e.ID }
func (e EquipmentBase) GetVendor() valueobject.Vendor     { return e.Vendor }
func (e EquipmentBase) GetModel() valueobject.Model       { return e.Model }
func (e EquipmentBase) GetIP() valueobject.IP             { return e.IP }
func (e EquipmentBase) GetLocation() valueobject.Location { return e.Location }

func NewEquipment(
	id valueobject.ID,
	vendor valueobject.Vendor,
	model valueobject.Model,
	ip valueobject.IP,
	location valueobject.Location,
) EquipmentBase {
	return EquipmentBase{
		ID:       id,
		Vendor:   vendor,
		Model:    model,
		IP:       ip,
		Location: location,
	}
}

func GetVendorPredicate(vendor valueobject.Vendor) Predicate[EquipmentBase] {
	return EqualPredicate(
		func(e EquipmentBase) valueobject.Vendor { return e.Vendor },
		vendor,
	)
}
