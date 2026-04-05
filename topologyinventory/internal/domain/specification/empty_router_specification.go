package specification

import (
	"topologyinventory/internal/domain/exception"
)

type EmptyRouterSpecification struct {
	BaseAbstractSpecification[any]
}

var _ AbstractSpecification[any] = (*EmptyRouterSpecification)(nil)

func NewEmptyRouterSpecification() EmptyRouterSpecification {
	spec := EmptyRouterSpecification{}
	spec.BaseAbstractSpecification = NewBaseAbstractSpecification[any](&spec)
	return spec
}

func (s EmptyRouterSpecification) IsSatisfiedBy(coreRouter any) bool {
	count, ok := routersLen(coreRouter)
	return ok && count == 0
}

func (s EmptyRouterSpecification) Check(coreRouter any) error {
	if s.IsSatisfiedBy(coreRouter) {
		return nil
	}

	return exception.NewGenericSpecificationError(
		"it isn't allowed to remove a core router with other routers attached to it",
	)
}
