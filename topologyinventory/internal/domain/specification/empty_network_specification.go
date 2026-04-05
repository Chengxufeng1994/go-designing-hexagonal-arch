package specification

import (
	"topologyinventory/internal/domain/exception"
)

type EmptyNetworkSpecification struct {
	BaseAbstractSpecification[any]
}

var _ AbstractSpecification[any] = (*EmptyNetworkSpecification)(nil)

func NewEmptyNetworkSpecification() EmptyNetworkSpecification {
	spec := EmptyNetworkSpecification{}
	spec.BaseAbstractSpecification = NewBaseAbstractSpecification[any](&spec)
	return spec
}

func (s EmptyNetworkSpecification) IsSatisfiedBy(networkSwitch any) bool {
	count, ok := switchNetworksLen(networkSwitch)
	return ok && count == 0
}

func (s EmptyNetworkSpecification) Check(networkSwitch any) error {
	if s.IsSatisfiedBy(networkSwitch) {
		return nil
	}

	return exception.NewGenericSpecificationError(
		"it's not possible to remove a switch with networks attached to it",
	)
}
