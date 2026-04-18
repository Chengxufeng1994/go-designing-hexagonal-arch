package specification

import (
	"topologyinventory/internal/domain/inventorycore/exception"
	"topologyinventory/internal/domain/valueobject"
)

type SameCountrySpecification struct {
	BaseAbstractSpecification[EquipmentReader]
	equipment EquipmentReader
}

var _ AbstractSpecification[EquipmentReader] = (*SameCountrySpecification)(nil)

func NewSameCountrySpecification(equipment EquipmentReader) SameCountrySpecification {
	spec := SameCountrySpecification{equipment: equipment}
	spec.BaseAbstractSpecification = NewBaseAbstractSpecification[EquipmentReader](&spec)
	return spec
}

func (s SameCountrySpecification) IsSatisfiedBy(candidate EquipmentReader) bool {
	// Core routers may be added regardless of country — matches Java's instanceof CoreRouter check.
	if rr, ok := candidate.(RouterReader); ok && rr.GetRouterType() == valueobject.RouterTypeCore {
		return true
	}
	return s.equipment.GetLocation().Country == candidate.GetLocation().Country
}

func (s SameCountrySpecification) Check(candidate EquipmentReader) error {
	if s.IsSatisfiedBy(candidate) {
		return nil
	}
	return exception.NewGenericSpecificationError("the equipments should be in the same country")
}
