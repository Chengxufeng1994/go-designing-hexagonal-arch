package router

import "topologyinventory/internal/domain/valueobject"

type LocationChange struct {
	Address   string  `json:"address"`
	City      string  `json:"city"`
	State     string  `json:"state"`
	ZipCode   int     `json:"zipCode"`
	Country   string  `json:"country"`
	Latitude  float32 `json:"latitude"`
	Longitude float32 `json:"longitude"`
}

func (l LocationChange) MapToDomain() valueobject.Location {
	return valueobject.NewLocation(
		l.Address,
		l.City,
		l.State,
		l.ZipCode,
		l.Country,
		l.Latitude,
		l.Longitude,
	)
}
