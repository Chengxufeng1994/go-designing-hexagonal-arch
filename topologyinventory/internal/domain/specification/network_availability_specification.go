package specification

import (
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

type NetworkAvailabilitySpecification struct {
	AbstractSpecification[entity.Router]
	address valueobject.IP
	name    string
	cidr    int
}

var _ Specification[entity.Router] = (*NetworkAvailabilitySpecification)(nil)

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
	spec.AbstractSpecification = NewAbstractSpecification[entity.Router](&spec)
	return spec
}

func (s NetworkAvailabilitySpecification) IsSatisfiedBy(router entity.Router) bool {
	for _, network := range router.RetrieveNetworks() {
		if network.Address == s.address &&
			network.Name == s.name &&
			network.Cidr == s.cidr {
			return false
		}
	}
	return true
}
