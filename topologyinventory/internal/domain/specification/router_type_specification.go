package specification

import (
	"topologyinventory/internal/domain/exception"
	"topologyinventory/internal/domain/valueobject"
)

type RouterTypeSpecification struct {
	BaseAbstractSpecification[any]
}

var _ Specification[any] = (*RouterTypeSpecification)(nil)

func NewRouterTypeSpecification() RouterTypeSpecification {
	spec := RouterTypeSpecification{}
	spec.BaseAbstractSpecification = NewBaseAbstractSpecification[any](&spec)
	return spec
}

func (s RouterTypeSpecification) IsSatisfiedBy(router any) bool {
	routerType, ok := routerType(router)
	if !ok {
		return false
	}

	return routerType.Equal(valueobject.RouterTypeEdge) ||
		routerType.Equal(valueobject.RouterTypeCore)
}

func (s RouterTypeSpecification) Check(router any) error {
	if s.IsSatisfiedBy(router) {
		return nil
	}

	return exception.NewGenericSpecificationError("router type is invalid")
}
