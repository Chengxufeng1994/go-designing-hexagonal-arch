package specification

import (
	"topologyinventory/internal/domain/inventorycore/exception"
	"topologyinventory/internal/domain/valueobject"
)

type NetworkAvailabilitySpecification struct {
	BaseAbstractSpecification[NetworkHolder]
	address valueobject.IP
	name    string
	cidr    int
}

var _ Specification[NetworkHolder] = (*NetworkAvailabilitySpecification)(nil)

func NewNetworkAvailabilitySpecification(
	address valueobject.IP,
	name string,
	cidr int,
) NetworkAvailabilitySpecification {
	spec := NetworkAvailabilitySpecification{
		address: address,
		name:    name,
		cidr:    cidr,
	}
	spec.BaseAbstractSpecification = NewBaseAbstractSpecification[NetworkHolder](&spec)
	return spec
}

func (s NetworkAvailabilitySpecification) IsSatisfiedBy(networkSwitch NetworkHolder) bool {
	for _, network := range networkSwitch.GetSwitchNetworks() {
		if network.NetworkAddress == s.address &&
			network.NetworkName == s.name &&
			network.NetworkCidr == s.cidr {
			return false
		}
	}
	return true
}

func (s NetworkAvailabilitySpecification) Check(networkSwitch NetworkHolder) error {
	if s.IsSatisfiedBy(networkSwitch) {
		return nil
	}
	return exception.NewGenericSpecificationError("network already exists")
}
