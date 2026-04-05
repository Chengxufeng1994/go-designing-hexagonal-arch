package entity

type Predicate[T any] func(T) bool

func EqualPredicate[T any, V comparable](
	extractor func(T) V,
	expected V,
) Predicate[T] {
	return func(target T) bool {
		return extractor(target) == expected
	}
}
