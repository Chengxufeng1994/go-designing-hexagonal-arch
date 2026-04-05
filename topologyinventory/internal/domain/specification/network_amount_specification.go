package specification

import (
	"fmt"

	"topologyinventory/internal/domain/exception"
)

const MaximumAllowedNetworks = 6

type NetworkAmountSpecification struct {
	BaseAbstractSpecification[any]
}

var _ Specification[any] = (*NetworkAmountSpecification)(nil)

func NewNetworkAmountSpecification() NetworkAmountSpecification {
	spec := NetworkAmountSpecification{}
	spec.BaseAbstractSpecification = NewBaseAbstractSpecification[any](&spec)
	return spec
}

func (s NetworkAmountSpecification) IsSatisfiedBy(networkSwitch any) bool {
	count, ok := switchNetworksLen(networkSwitch)
	return ok && count <= MaximumAllowedNetworks
}

func (s NetworkAmountSpecification) Check(networkSwitch any) error {
	if s.IsSatisfiedBy(networkSwitch) {
		return nil
	}

	return exception.NewGenericSpecificationError(
		fmt.Sprintf("switch cannot have more than %d networks", MaximumAllowedNetworks),
	)
}
