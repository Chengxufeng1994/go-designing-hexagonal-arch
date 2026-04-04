package specification

const MinimumAllowedCIDR = 8

type CIDRSpecification struct {
	AbstractSpecification[int]
}

var _ Specification[int] = (*CIDRSpecification)(nil)

func NewCIDRSpecification() CIDRSpecification {
	spec := CIDRSpecification{}
	spec.AbstractSpecification = NewAbstractSpecification[int](&spec)
	return spec
}

func (s CIDRSpecification) IsSatisfiedBy(cidr int) bool {
	return cidr >= MinimumAllowedCIDR
}
