package router

import "topologyinventory/internal/domain/valueobject"

type CreateRouter struct {
	Vendor     valueobject.Vendor     `json:"vendor"`
	Model      valueobject.Model      `json:"model"`
	IP         string                 `json:"ip"`
	Location   valueobject.Location   `json:"location"`
	RouterType valueobject.RouterType `json:"routerType"`
}
