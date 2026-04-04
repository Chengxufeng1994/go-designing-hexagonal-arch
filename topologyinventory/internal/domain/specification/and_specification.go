package specification

type AndSpecification[T any] struct {
	left  Specification[T]
	right Specification[T]
}

var _ Specification[int] = (*AndSpecification[int])(nil)

func (s AndSpecification[T]) IsSatisfiedBy(t T) bool {
	return s.left.IsSatisfiedBy(t) && s.right.IsSatisfiedBy(t)
}

func (s AndSpecification[T]) And(specification Specification[T]) Specification[T] {
	return AndSpecification[T]{
		left:  s,
		right: specification,
	}
}
