package specification

import (
	"errors"

	"topologyinventory/internal/domain/valueobject"
)

var ErrCountryNotAllowed = errors.New("this country is not allowed for your operation")

type AllowedCountrySpecification struct {
	BaseAbstractSpecification[valueobject.Location]
	allowedCountries []string
}

func NewAllowedCountrySpecification() AllowedCountrySpecification {
	spec := AllowedCountrySpecification{
		allowedCountries: []string{"Germany", "France", "Italy", "United States"},
	}
	spec.BaseAbstractSpecification = NewBaseAbstractSpecification[valueobject.Location](spec)
	return spec
}

func (s AllowedCountrySpecification) IsSatisfiedBy(location valueobject.Location) bool {
	for _, allowedCountry := range s.allowedCountries {
		if allowedCountry == location.Country {
			return true
		}
	}

	return false
}

func (s AllowedCountrySpecification) Check(location valueobject.Location) error {
	if !s.IsSatisfiedBy(location) {
		return ErrCountryNotAllowed
	}

	return nil
}
