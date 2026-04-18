package specification

import (
	"fmt"

	"topologyinventory/internal/domain/inventorycore/exception"
)

const MinimumAllowedCIDR = 8

type CIDRSpecification struct {
	BaseAbstractSpecification[int]
}

var _ Specification[int] = (*CIDRSpecification)(nil)

func NewCIDRSpecification() CIDRSpecification {
	spec := CIDRSpecification{}
	spec.BaseAbstractSpecification = NewBaseAbstractSpecification[int](&spec)
	return spec
}

func (s CIDRSpecification) IsSatisfiedBy(cidr int) bool {
	return cidr >= MinimumAllowedCIDR
}

func (s CIDRSpecification) Check(cidr int) error {
	if s.IsSatisfiedBy(cidr) {
		return nil
	}

	return exception.NewGenericSpecificationError(
		fmt.Sprintf("cidr must be greater than or equal to %d", MinimumAllowedCIDR),
	)
}
