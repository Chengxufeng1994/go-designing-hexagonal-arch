package specification

import "topologyinventory/internal/domain/inventorycore/exception"

type AndSpecification[T any] struct {
	BaseAbstractSpecification[T]
	left  Specification[T]
	right Specification[T]
}

var _ AbstractSpecification[any] = (*AndSpecification[any])(nil)

func NewAndSpecification[T any](left, right Specification[T]) AndSpecification[T] {
	spec := AndSpecification[T]{
		left:  left,
		right: right,
	}
	spec.BaseAbstractSpecification = NewBaseAbstractSpecification[T](&spec)
	return spec
}

func (s AndSpecification[T]) IsSatisfiedBy(t T) bool {
	return s.left.IsSatisfiedBy(t) && s.right.IsSatisfiedBy(t)
}

func (s AndSpecification[T]) Check(t T) error {
	if s.IsSatisfiedBy(t) {
		return nil
	}

	return exception.NewGenericSpecificationError("and specification failed")
}
