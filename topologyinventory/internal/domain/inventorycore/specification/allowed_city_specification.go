package specification

import (
	"errors"

	"topologyinventory/internal/domain/valueobject"
)

var ErrCityNotAllowed = errors.New("this city is not allowed for your operation")

type AllowedCitySpecification struct {
	BaseAbstractSpecification[valueobject.Location]
	allowedCities []string
}

func NewAllowedCitySpecification() AllowedCitySpecification {
	spec := AllowedCitySpecification{
		allowedCities: []string{"Berlin", "Paris", "Rome", "New York"},
	}
	spec.BaseAbstractSpecification = NewBaseAbstractSpecification[valueobject.Location](spec)
	return spec
}

func (s AllowedCitySpecification) IsSatisfiedBy(location valueobject.Location) bool {
	for _, allowedCity := range s.allowedCities {
		if allowedCity == location.City {
			return true
		}
	}

	return false
}

func (s AllowedCitySpecification) Check(location valueobject.Location) error {
	if !s.IsSatisfiedBy(location) {
		return ErrCityNotAllowed
	}

	return nil
}
