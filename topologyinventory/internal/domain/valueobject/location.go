package valueobject

import (
	"fmt"
	"strings"
)

type Location struct {
	Address   string
	City      string
	State     string
	ZipCode   int
	Country   string
	Latitude  float32
	Longitude float32
}

func NewLocation(
	address string,
	city string,
	state string,
	zipCode int,
	country string,
	latitude float32,
	longitude float32,
) Location {
	return Location{
		Address:   strings.TrimSpace(address),
		City:      strings.TrimSpace(city),
		State:     strings.TrimSpace(state),
		ZipCode:   zipCode,
		Country:   strings.TrimSpace(country),
		Latitude:  latitude,
		Longitude: longitude,
	}
}

func (l Location) Equal(other Location) bool {
	return l == other
}

func (l Location) String() string {
	return fmt.Sprintf(
		"Location {\n  address = %s\n  city = %s\n  state = %s\n  zipCode = %d\n  country = %s\n  latitude = %v\n  longitude = %v\n}",
		l.Address,
		l.City,
		l.State,
		l.ZipCode,
		l.Country,
		l.Latitude,
		l.Longitude,
	)
}
