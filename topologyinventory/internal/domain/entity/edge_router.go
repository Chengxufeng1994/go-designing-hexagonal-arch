package entity

import (
	"errors"

	"topologyinventory/internal/domain/specification"
	"topologyinventory/internal/domain/valueobject"
)

var (
	ErrSwitchCountryMismatch  = errors.New("switch country mismatch")
	ErrSwitchIPConflict       = errors.New("switch ip conflicts with edge router")
	ErrSwitchNetworksNotEmpty = errors.New("switch networks not empty")
)

type EdgeRouter struct {
	Router
	Switches map[valueobject.ID]Switch
}

func NewEdgeRouter(
	id valueobject.ID,
	vendor valueobject.Vendor,
	model valueobject.Model,
	ip valueobject.IP,
	location valueobject.Location,
	switches map[valueobject.ID]Switch,
) EdgeRouter {
	if switches == nil {
		switches = map[valueobject.ID]Switch{}
	}

	return EdgeRouter{
		Router:   NewRouter(id, vendor, model, ip, location, valueobject.RouterTypeEdge),
		Switches: switches,
	}
}

func (r EdgeRouter) GetSwitches() map[valueobject.ID]Switch {
	cloned := make(map[valueobject.ID]Switch, len(r.Switches))
	for id, sw := range r.Switches {
		cloned[id] = sw
	}
	return cloned
}

func (r *EdgeRouter) AddSwitch(anySwitch Switch) error {
	sameCountrySpec := specification.NewSameCountrySpecification(*r)
	if err := sameCountrySpec.Check(anySwitch); err != nil {
		return ErrSwitchCountryMismatch
	}

	sameIPSpec := specification.NewSameIPSpecification(*r)
	if err := sameIPSpec.Check(anySwitch); err != nil {
		return ErrSwitchIPConflict
	}

	r.Switches[anySwitch.ID] = anySwitch
	return nil
}

func (r *EdgeRouter) RemoveSwitch(anySwitch Switch) (Switch, error) {
	emptyNetworkSpec := specification.NewEmptyNetworkSpecification()
	if err := emptyNetworkSpec.Check(anySwitch); err != nil {
		return Switch{}, ErrSwitchNetworksNotEmpty
	}

	removed := r.Switches[anySwitch.ID]
	delete(r.Switches, anySwitch.ID)
	return removed, nil
}
