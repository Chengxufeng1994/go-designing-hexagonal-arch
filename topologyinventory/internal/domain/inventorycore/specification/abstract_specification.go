package specification

type AbstractSpecification[T any] interface {
	Specification[T]
	Check(t T) error
}

type BaseAbstractSpecification[T any] struct {
	self AbstractSpecification[T]
}

func NewBaseAbstractSpecification[T any](
	self AbstractSpecification[T],
) BaseAbstractSpecification[T] {
	return BaseAbstractSpecification[T]{self: self}
}

func (s BaseAbstractSpecification[T]) And(
	specification Specification[T],
) Specification[T] {
	return NewAndSpecification[T](s.self, specification)
}
