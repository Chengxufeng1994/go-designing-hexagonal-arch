package specification

import (
	"reflect"
	"topologyinventory/internal/domain/exception"
)

type SameCountrySpecification struct {
	BaseAbstractSpecification[any]
	equipment any
}

var _ AbstractSpecification[any] = (*SameCountrySpecification)(nil)

func NewSameCountrySpecification(equipment any) SameCountrySpecification {
	spec := SameCountrySpecification{equipment: equipment}
	spec.BaseAbstractSpecification = NewBaseAbstractSpecification[any](&spec)
	return spec
}

func (s SameCountrySpecification) IsSatisfiedBy(candidate any) bool {
	kind := reflect.TypeOf(candidate)
	for kind != nil && kind.Kind() == reflect.Pointer {
		kind = kind.Elem()
	}
	if kind != nil && kind.Name() == "CoreRouter" {
		return true
	}

	left, ok := locationCountry(s.equipment)
	if !ok {
		return false
	}

	right, ok := locationCountry(candidate)
	if !ok {
		return false
	}

	return left == right
}

func (s SameCountrySpecification) Check(candidate any) error {
	if s.IsSatisfiedBy(candidate) {
		return nil
	}

	return exception.NewGenericSpecificationError("the equipments should be in the same country")
}
