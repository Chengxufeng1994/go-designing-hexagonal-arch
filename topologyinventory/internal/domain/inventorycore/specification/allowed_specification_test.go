package specification_test

import (
	"testing"

	"topologyinventory/internal/domain/inventorycore/specification"
	"topologyinventory/internal/domain/valueobject"
)

func TestAllowedCountrySpecificationCheck(t *testing.T) {
	spec := specification.NewAllowedCountrySpecification()

	if err := spec.Check(valueobject.NewLocation("street", "Berlin", "BE", 10115, "Germany", 1, 1)); err != nil {
		t.Fatalf("expected allowed country, got error %v", err)
	}

	if err := spec.Check(valueobject.NewLocation("street", "Tokyo", "TK", 100, "Japan", 1, 1)); err == nil {
		t.Fatal("expected disallowed country error")
	}
}

func TestAllowedCitySpecificationCheck(t *testing.T) {
	spec := specification.NewAllowedCitySpecification()

	if err := spec.Check(valueobject.NewLocation("street", "Berlin", "BE", 10115, "Germany", 1, 1)); err != nil {
		t.Fatalf("expected allowed city, got error %v", err)
	}

	if err := spec.Check(valueobject.NewLocation("street", "Munich", "BY", 80331, "Germany", 1, 1)); err == nil {
		t.Fatal("expected disallowed city error")
	}
}
