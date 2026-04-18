package specification

import "topologyinventory/internal/domain/inventorycore/exception"

type EmptyRouterSpecification struct {
	BaseAbstractSpecification[RouterHolder]
}

var _ AbstractSpecification[RouterHolder] = (*EmptyRouterSpecification)(nil)

func NewEmptyRouterSpecification() EmptyRouterSpecification {
	spec := EmptyRouterSpecification{}
	spec.BaseAbstractSpecification = NewBaseAbstractSpecification[RouterHolder](&spec)
	return spec
}

func (s EmptyRouterSpecification) IsSatisfiedBy(coreRouter RouterHolder) bool {
	return coreRouter.GetRouterCount() == 0
}

func (s EmptyRouterSpecification) Check(coreRouter RouterHolder) error {
	if s.IsSatisfiedBy(coreRouter) {
		return nil
	}
	return exception.NewGenericSpecificationError(
		"it isn't allowed to remove a core router with other routers attached to it",
	)
}
