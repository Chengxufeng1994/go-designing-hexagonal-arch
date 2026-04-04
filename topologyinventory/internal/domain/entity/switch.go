package entity

import (
	"fmt"

	"topologyinventory/internal/domain/valueobject"
)

type Switch struct {
	switchType valueobject.SwitchType
	switchID   valueobject.SwitchID
	networks   []valueobject.Network
	address    valueobject.IP
}

func NewSwitch(
	switchType valueobject.SwitchType,
	switchID valueobject.SwitchID,
	networks []valueobject.Network,
	address valueobject.IP,
) Switch {
	return Switch{
		switchType: switchType,
		switchID:   switchID,
		networks:   append([]valueobject.Network{}, networks...),
		address:    address,
	}
}

func (s Switch) AddNetwork(network valueobject.Network, router Router) Switch {
	newNetworks := append([]valueobject.Network{}, router.RetrieveNetworks()...)
	newNetworks = append(newNetworks, network)

	return Switch{
		switchType: s.switchType,
		switchID:   s.switchID,
		networks:   newNetworks,
		address:    s.address,
	}
}

func (s Switch) GetSwitchType() valueobject.SwitchType {
	return s.switchType
}

func (s Switch) GetSwitchID() valueobject.SwitchID {
	return s.switchID
}

func (s Switch) GetNetworks() []valueobject.Network {
	return append([]valueobject.Network{}, s.networks...)
}

func (s Switch) GetAddress() valueobject.IP {
	return s.address
}

func (s Switch) String() string {
	return fmt.Sprintf(
		"Switch {\n  switchType = %s\n  switchId = %s\n  networks = %v\n  address = %s\n}",
		s.switchType.String(),
		s.switchID.String(),
		s.networks,
		s.address.String(),
	)
}
