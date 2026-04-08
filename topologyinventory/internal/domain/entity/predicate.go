package entity

import "topologyinventory/internal/domain/valueobject"

type Predicate[T any] func(T) bool

func EqualPredicate[T any, V comparable](
	extractor func(T) V,
	expected V,
) Predicate[T] {
	return func(target T) bool {
		return extractor(target) == expected
	}
}

func GetNetworkNamePredicate(networkName string) Predicate[valueobject.Network] {
	return EqualPredicate(
		func(n valueobject.Network) string { return n.NetworkName },
		networkName,
	)
}
