package specification

import (
	"topologyinventory/internal/domain/exception"
)

type EmptySwitchSpecification struct {
	BaseAbstractSpecification[any]
}

var _ AbstractSpecification[any] = (*EmptySwitchSpecification)(nil)

func NewEmptySwitchSpecification() EmptySwitchSpecification {
	spec := EmptySwitchSpecification{}
	spec.BaseAbstractSpecification = NewBaseAbstractSpecification[any](&spec)
	return spec
}

func (s EmptySwitchSpecification) IsSatisfiedBy(edgeRouter any) bool {
	count, ok := switchesLen(edgeRouter)
	return ok && count == 0
}

func (s EmptySwitchSpecification) Check(edgeRouter any) error {
	if s.IsSatisfiedBy(edgeRouter) {
		return nil
	}

	return exception.NewGenericSpecificationError(
		"it isn't allowed to remove an edge router with a switch attached to it",
	)
}
