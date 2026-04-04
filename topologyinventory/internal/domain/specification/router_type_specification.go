package specification

import (
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

type RouterTypeSpecification struct {
	AbstractSpecification[entity.Router]
}

var _ Specification[entity.Router] = (*RouterTypeSpecification)(nil)

func NewRouterTypeSpecification() RouterTypeSpecification {
	spec := RouterTypeSpecification{}
	spec.AbstractSpecification = NewAbstractSpecification[entity.Router](&spec)
	return spec
}

func (s RouterTypeSpecification) IsSatisfiedBy(router entity.Router) bool {
	routerType := router.GetRouterType()
	return routerType.Equal(valueobject.RouterTypeEdge) ||
		routerType.Equal(valueobject.RouterTypeCore)
}
