package specification

import "topologyinventory/internal/domain/entity"

const MaximumAllowedNetworks = 6

type NetworkAmountSpecification struct {
	AbstractSpecification[entity.Router]
}

var _ Specification[entity.Router] = (*NetworkAmountSpecification)(nil)

func NewNetworkAmountSpecification() NetworkAmountSpecification {
	spec := NetworkAmountSpecification{}
	spec.AbstractSpecification = NewAbstractSpecification[entity.Router](&spec)
	return spec
}

func (s NetworkAmountSpecification) IsSatisfiedBy(router entity.Router) bool {
	return len(router.RetrieveNetworks()) <= MaximumAllowedNetworks
}
