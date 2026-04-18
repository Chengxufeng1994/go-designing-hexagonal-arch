package specification

import (
	"fmt"

	"topologyinventory/internal/domain/inventorycore/exception"
)

const MaximumAllowedNetworks = 6

type NetworkAmountSpecification struct {
	BaseAbstractSpecification[NetworkHolder]
}

var _ Specification[NetworkHolder] = (*NetworkAmountSpecification)(nil)

func NewNetworkAmountSpecification() NetworkAmountSpecification {
	spec := NetworkAmountSpecification{}
	spec.BaseAbstractSpecification = NewBaseAbstractSpecification[NetworkHolder](&spec)
	return spec
}

func (s NetworkAmountSpecification) IsSatisfiedBy(networkSwitch NetworkHolder) bool {
	return len(networkSwitch.GetSwitchNetworks()) <= MaximumAllowedNetworks
}

func (s NetworkAmountSpecification) Check(networkSwitch NetworkHolder) error {
	if s.IsSatisfiedBy(networkSwitch) {
		return nil
	}
	return exception.NewGenericSpecificationError(
		fmt.Sprintf("switch cannot have more than %d networks", MaximumAllowedNetworks),
	)
}
