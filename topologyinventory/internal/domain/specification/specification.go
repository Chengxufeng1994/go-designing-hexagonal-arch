package specification

type Specification[T any] interface {
	IsSatisfiedBy(t T) bool
	And(specification Specification[T]) Specification[T]
}
