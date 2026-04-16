package aswitch

import "topologyinventory/internal/domain/valueobject"

type CreateSwitch struct {
	Vendor     valueobject.Vendor     `json:"vendor"`
	Model      valueobject.Model      `json:"model"`
	IP         string                 `json:"ip"`
	Location   valueobject.Location   `json:"location"`
	SwitchType valueobject.SwitchType `json:"switchType"`
}
