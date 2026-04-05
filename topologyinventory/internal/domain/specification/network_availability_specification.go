package specification

import (
	"topologyinventory/internal/domain/exception"
	"topologyinventory/internal/domain/valueobject"
)

type NetworkAvailabilitySpecification struct {
	BaseAbstractSpecification[any]
	address valueobject.IP
	name    string
	cidr    int
}

var _ Specification[any] = (*NetworkAvailabilitySpecification)(nil)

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
	spec.BaseAbstractSpecification = NewBaseAbstractSpecification[any](&spec)
	return spec
}

func (s NetworkAvailabilitySpecification) IsSatisfiedBy(networkSwitch any) bool {
	networks, ok := switchNetworks(networkSwitch)
	if !ok {
		return false
	}

	for _, network := range networks {
		if network.NetworkAddress == s.address &&
			network.NetworkName == s.name &&
			network.NetworkCidr == s.cidr {
			return false
		}
	}
	return true
}

func (s NetworkAvailabilitySpecification) Check(networkSwitch any) error {
	if s.IsSatisfiedBy(networkSwitch) {
		return nil
	}

	return exception.NewGenericSpecificationError("network already exists")
}
