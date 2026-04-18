package specification

import "topologyinventory/internal/domain/inventorycore/exception"

type EmptySwitchSpecification struct {
	BaseAbstractSpecification[SwitchHolder]
}

var _ AbstractSpecification[SwitchHolder] = (*EmptySwitchSpecification)(nil)

func NewEmptySwitchSpecification() EmptySwitchSpecification {
	spec := EmptySwitchSpecification{}
	spec.BaseAbstractSpecification = NewBaseAbstractSpecification[SwitchHolder](&spec)
	return spec
}

func (s EmptySwitchSpecification) IsSatisfiedBy(edgeRouter SwitchHolder) bool {
	return edgeRouter.GetSwitchCount() == 0
}

func (s EmptySwitchSpecification) Check(edgeRouter SwitchHolder) error {
	if s.IsSatisfiedBy(edgeRouter) {
		return nil
	}
	return exception.NewGenericSpecificationError(
		"it isn't allowed to remove an edge router with a switch attached to it",
	)
}
