package specification

import (
	"topologyinventory/internal/domain/exception"
)

type SameIPSpecification struct {
	BaseAbstractSpecification[any]
	equipment any
}

var _ AbstractSpecification[any] = (*SameIPSpecification)(nil)

func NewSameIPSpecification(equipment any) SameIPSpecification {
	spec := SameIPSpecification{equipment: equipment}
	spec.BaseAbstractSpecification = NewBaseAbstractSpecification[any](&spec)
	return spec
}

func (s SameIPSpecification) IsSatisfiedBy(candidate any) bool {
	left, ok := equipmentIP(s.equipment)
	if !ok {
		return false
	}

	right, ok := equipmentIP(candidate)
	if !ok {
		return false
	}

	return left.Value() != right.Value()
}

func (s SameIPSpecification) Check(candidate any) error {
	if s.IsSatisfiedBy(candidate) {
		return nil
	}

	return exception.NewGenericSpecificationError("it's not possible to attach routers with the same IP")
}
