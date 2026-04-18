package specification

import "topologyinventory/internal/domain/inventorycore/exception"

type SameIPSpecification struct {
	BaseAbstractSpecification[EquipmentReader]
	equipment EquipmentReader
}

var _ AbstractSpecification[EquipmentReader] = (*SameIPSpecification)(nil)

func NewSameIPSpecification(equipment EquipmentReader) SameIPSpecification {
	spec := SameIPSpecification{equipment: equipment}
	spec.BaseAbstractSpecification = NewBaseAbstractSpecification[EquipmentReader](&spec)
	return spec
}

func (s SameIPSpecification) IsSatisfiedBy(candidate EquipmentReader) bool {
	return s.equipment.GetIP().Value() != candidate.GetIP().Value()
}

func (s SameIPSpecification) Check(candidate EquipmentReader) error {
	if s.IsSatisfiedBy(candidate) {
		return nil
	}
	return exception.NewGenericSpecificationError("it's not possible to attach routers with the same IP")
}
