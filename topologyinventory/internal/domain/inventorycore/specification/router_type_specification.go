package specification

import (
	"topologyinventory/internal/domain/inventorycore/exception"
	"topologyinventory/internal/domain/valueobject"
)

type RouterTypeSpecification struct {
	BaseAbstractSpecification[RouterReader]
}

var _ Specification[RouterReader] = (*RouterTypeSpecification)(nil)

func NewRouterTypeSpecification() RouterTypeSpecification {
	spec := RouterTypeSpecification{}
	spec.BaseAbstractSpecification = NewBaseAbstractSpecification[RouterReader](&spec)
	return spec
}

func (s RouterTypeSpecification) IsSatisfiedBy(router RouterReader) bool {
	rt := router.GetRouterType()
	return rt.Equal(valueobject.RouterTypeEdge) || rt.Equal(valueobject.RouterTypeCore)
}

func (s RouterTypeSpecification) Check(router RouterReader) error {
	if s.IsSatisfiedBy(router) {
		return nil
	}
	return exception.NewGenericSpecificationError("router type is invalid")
}
