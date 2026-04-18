package entity

import (
	"fmt"

	"topologyinventory/internal/domain/inventorycore/specification"
	"topologyinventory/internal/domain/valueobject"
)

type Switch struct {
	EquipmentBase
	RouterID       valueobject.ID
	SwitchType     valueobject.SwitchType
	SwitchNetworks []valueobject.Network
}

func NewSwitch(
	id valueobject.ID,
	routerId valueobject.ID,
	vendor valueobject.Vendor,
	model valueobject.Model,
	ip valueobject.IP,
	location valueobject.Location,
	switchType valueobject.SwitchType,
	networks []valueobject.Network,
) Switch {
	return Switch{
		EquipmentBase:  NewEquipment(id, vendor, model, ip, location),
		RouterID:       routerId,
		SwitchType:     switchType,
		SwitchNetworks: append([]valueobject.Network{}, networks...),
	}
}

func (s *Switch) SetRouterID(routerId valueobject.ID) {
	s.RouterID = routerId
}

func (s *Switch) AddNetworkToSwitch(network valueobject.Network) bool {
	availabilitySpec := specification.NewNetworkAvailabilitySpecification(
		network.NetworkAddress,
		network.NetworkName,
		network.NetworkCidr,
	)
	if !availabilitySpec.IsSatisfiedBy(s) {
		return false
	}

	cidrSpec := specification.NewCIDRSpecification()
	if !cidrSpec.IsSatisfiedBy(network.NetworkCidr) {
		return false
	}

	amountSpec := specification.NewNetworkAmountSpecification()
	if !amountSpec.IsSatisfiedBy(s) {
		return false
	}

	s.SwitchNetworks = append(s.SwitchNetworks, network)
	return true
}

func (s *Switch) RemoveNetworkFromSwitch(network valueobject.Network) bool {
	for index, existing := range s.SwitchNetworks {
		if existing == network {
			s.SwitchNetworks = append(s.SwitchNetworks[:index], s.SwitchNetworks[index+1:]...)
			return true
		}
	}

	return false
}

func (s Switch) GetSwitchNetworks() []valueobject.Network {
	return s.SwitchNetworks
}

func (s Switch) String() string {
	return fmt.Sprintf(
		"Switch {\n  switchType = %s\n  switchId = %s\n}",
		s.SwitchType.String(),
		s.ID.String(),
	)
}

func GetSwitchTypePredicate(switchType valueobject.SwitchType) Predicate[Switch] {
	return EqualPredicate(
		func(s Switch) valueobject.SwitchType { return s.SwitchType },
		switchType,
	)
}

func GetNetworkProtocolPredicate(protocol valueobject.Protocol) Predicate[valueobject.Network] {
	return EqualPredicate(
		func(network valueobject.Network) valueobject.Protocol { return network.NetworkAddress.Protocol },
		protocol,
	)
}
