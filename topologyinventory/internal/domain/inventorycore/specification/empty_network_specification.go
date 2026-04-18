package specification

import "topologyinventory/internal/domain/inventorycore/exception"

type EmptyNetworkSpecification struct {
	BaseAbstractSpecification[NetworkHolder]
}

var _ AbstractSpecification[NetworkHolder] = (*EmptyNetworkSpecification)(nil)

func NewEmptyNetworkSpecification() EmptyNetworkSpecification {
	spec := EmptyNetworkSpecification{}
	spec.BaseAbstractSpecification = NewBaseAbstractSpecification[NetworkHolder](&spec)
	return spec
}

func (s EmptyNetworkSpecification) IsSatisfiedBy(networkSwitch NetworkHolder) bool {
	return len(networkSwitch.GetSwitchNetworks()) == 0
}

func (s EmptyNetworkSpecification) Check(networkSwitch NetworkHolder) error {
	if s.IsSatisfiedBy(networkSwitch) {
		return nil
	}
	return exception.NewGenericSpecificationError(
		"it's not possible to remove a switch with networks attached to it",
	)
}
