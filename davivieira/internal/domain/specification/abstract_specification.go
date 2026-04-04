package specification

type AbstractSpecification[T any] struct {
	self Specification[T]
}

var _ Specification[int] = (*AbstractSpecification[int])(nil)

func NewAbstractSpecification[T any](self Specification[T]) AbstractSpecification[T] {
	return AbstractSpecification[T]{self: self}
}

func (s AbstractSpecification[T]) IsSatisfiedBy(t T) bool {
	return true
}

func (s AbstractSpecification[T]) And(specification Specification[T]) Specification[T] {
	left := s.self
	if left == nil {
		left = s
	}

	return AndSpecification[T]{
		left:  left,
		right: specification,
	}
}
